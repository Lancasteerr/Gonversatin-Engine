import { api, WebError, type Doll, type Turn } from '../api'
import { saveDraft } from './draft'
import { mergeTurns, sendFailure, type Session } from './session'

interface VioletState extends Session {
  doll?: Doll
  resetting?: boolean
}

const empty: VioletState = { turns: [], loaded: false }
const conflict = (err: unknown) => err instanceof WebError && err.status === 409

// 独立于普通会话列表。页面切换时保留请求，重置后只持有新会话。
export class VioletSession {
  constructor(private readonly forgetPosition?: (key: string) => void) {}

  private state = empty
  private listeners = new Set<() => void>()
  snapshot = () => this.state
  subscribe = (notify: () => void) => {
    this.listeners.add(notify)
    return () => {
      this.listeners.delete(notify)
    }
  }

  get key() {
    return 'violet:' + (this.state.doll?.conversation_id ?? 'pending')
  }

  private update(patch: Partial<VioletState>) {
    this.state = { ...this.state, ...patch }
    this.listeners.forEach((notify) => notify())
  }

  // 发生跨标签页重置时一并丢弃旧草稿、游标和乐观消息。
  private bind(doll: Doll) {
    if (this.state.doll?.conversation_id === doll.conversation_id) return
    if (this.state.doll) {
      saveDraft(this.key, '')
      this.forgetPosition?.(this.key)
    }
    this.state = empty
    this.update({ doll, loading: true })
  }

  async load(older = false) {
    const { waiting, loading, resetting, cursor } = this.state
    if (waiting || loading || resetting || (older && !cursor)) return
    await this.read(older)
  }

  // 每次进入或手动刷新时核对绑定。翻页只读已知会话，冲突时最多重新同步一次。
  private async read(older: boolean, retry = true, notice?: string): Promise<void> {
    this.update({ loading: true, loadError: undefined })
    let reading = this.state
    try {
      const doll = older && reading.doll ? reading.doll : await api.doll()
      if (this.state !== reading) return
      // 其他标签页已切换会话时，明确告知用户旧请求不会转发到新会话。
      if (reading.doll && reading.doll.conversation_id !== doll.conversation_id)
        notice = 'This conversation was reset. Showing the current conversation.'
      this.bind(doll)
      reading = this.state
      const page = await api.dollHistory(doll, older ? reading.cursor : undefined)
      // 发送或重置可能先于历史请求完成。
      if (this.state !== reading) return
      const merged = mergeTurns(reading.turns, page.items, older)
      this.update({
        turns: merged.turns,
        loaded: true,
        loading: false,
        cursor: merged.keptOlder ? reading.cursor : page.next_cursor,
        local: undefined,
        error: older ? reading.error : notice,
      })
    } catch (err) {
      if (this.state !== reading) return
      if (retry && conflict(err)) return this.read(false, false, notice)
      this.update({ loading: false, loadError: 'Couldn’t load Violet. Refresh to try again.' })
    }
  }

  async send(text: string) {
    const { doll, loaded, waiting, resetting } = this.state
    if (!doll || !loaded || waiting || resetting) return
    const local: Turn = {
      user: text,
      seq: 'local',
      created_at: new Date().toISOString(),
      reply: null,
    }
    this.update({ local, waiting: true, loading: false, error: undefined, loadError: undefined })
    try {
      const { reply } = await api.dollSend(doll, text)
      saveDraft(this.key, '')
      this.update({ local: { ...local, reply }, waiting: false })
    } catch (err) {
      const error = sendFailure(err instanceof WebError ? err.status : undefined)
      this.update({ waiting: false, local: undefined, error })
      if (conflict(err)) {
        this.update({ loaded: false })
        await this.read(false, true, 'Conversation is busy. Check before sending again.')
      }
      return
    }
    await this.load()
  }

  // 仅确认时的会话可以被重置。结果未知时查回绑定，不重放写请求。
  async reset(expectedKey: string) {
    const { doll, loaded, waiting, resetting } = this.state
    if (!doll || !loaded || waiting || resetting || expectedKey !== this.key) return
    this.update({ resetting: true, loading: false, error: undefined, loadError: undefined })
    try {
      const next = await api.dollReset(doll)
      this.bind(next)
      this.update({ loaded: true, loading: false, resetting: false })
    } catch {
      this.update({ resetting: false, loaded: false })
      await this.read(false, true, 'Conversation was not reset. Check the messages and try again.')
    }
  }
}
