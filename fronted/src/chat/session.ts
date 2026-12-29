import { api, WebError, type Turn } from '../api'
import { draft, saveDraft } from './draft'

export interface Session {
  turns: Turn[]
  loaded: boolean
  loading?: boolean
  cursor?: string
  waiting?: boolean
  error?: string
  loadError?: string
  local?: Turn
}

const empty: Session = { turns: [], loaded: false }
export const isSaved = (id: string) => /^[1-9]\d*$/.test(id)
export const freshKey = () => 'new-' + crypto.randomUUID()

export function sendFailure(status?: number) {
  switch (status) {
    case 400:
      return 'Please check your message.'
    case 413:
      return 'Message too long. Shorten it to send.'
    case 404:
      return 'Conversation not found.'
    case 409:
      return 'A reply is still in progress. Check back in a moment.'
    case 504:
      return 'The reply timed out. Refresh to check the conversation.'
    case 500:
    case 503:
      return 'Couldn’t finish the reply. Check your conversation history.'
    default:
      return 'Connection lost. Refresh later to check for a reply.'
  }
}

// 只在当前页面生命周期缓存消息。请求由会话持有，不跟随聊天页面卸载。
export class Conversations {
  private sessions = new Map<string, Session>()
  private ids = new Map<string, string>()
  private listeners = new Set<() => void>()
  private revision = 0
  activity = 0
  subscribe = (notify: () => void) => {
    this.listeners.add(notify)
    return () => {
      this.listeners.delete(notify)
    }
  }
  snapshot = () => this.revision
  refreshList = () => {
    this.activity++
    this.revision++
    this.listeners.forEach((notify) => notify())
  }
  get(id: string) {
    return this.sessions.get(id) ?? empty
  }
  resolved(key: string) {
    return this.ids.get(key)
  }
  temporary() {
    return [...this.sessions].filter(([key]) => !isSaved(key))
  }
  private update(key: string, patch: Partial<Session>) {
    this.sessions.set(key, { ...this.get(key), ...patch })
    this.revision++
    this.listeners.forEach((notify) => notify())
  }

  async load(id: string, older = false) {
    const before = this.get(id)
    if (!isSaved(id) || before.waiting || before.loading || (older && !before.cursor)) return
    this.update(id, { loading: true, loadError: undefined })
    const reading = this.get(id)
    try {
      const page = await api.history(id, older ? before.cursor : undefined)
      // 发送取代旧的读取时，不允许旧响应覆盖刚提交的记录。
      if (this.get(id) !== reading) return
      const merged = mergeTurns(before.turns, page.items, older)
      this.update(id, {
        turns: merged.turns,
        loaded: true,
        loading: false,
        cursor: merged.keptOlder ? before.cursor : page.next_cursor,
        local: undefined,
        error: undefined,
      })
    } catch (err) {
      if (this.get(id) === reading)
        this.update(id, {
          loading: false,
          loadError:
            err instanceof WebError && err.status === 404
              ? 'Conversation not found.'
              : 'Couldn’t load messages.',
        })
    }
  }

  async send(key: string, text: string) {
    if (this.get(key).waiting) return
    const saved = isSaved(key)
    if (!saved && !this.sessions.has(key)) {
      saveDraft(key, text)
      saveDraft('new', '')
    }
    const local: Turn = {
      user: text,
      seq: 'local',
      created_at: new Date().toISOString(),
      reply: null,
    }
    this.update(key, {
      waiting: true,
      local,
      loading: false,
      error: undefined,
      loadError: undefined,
    })
    let id = key
    let error: string | undefined
    let reply: string | null = null
    try {
      const data = await api.send(text, saved ? key : undefined)
      id = data.conversation_id
      reply = data.reply
    } catch (err) {
      const failure = err instanceof WebError ? err : undefined
      id = failure?.conversationId ?? key
      error = sendFailure(failure?.status)
    }
    if (id !== key) {
      this.ids.set(key, id)
      this.sessions.delete(key)
    }
    // 只清除本次提交的文本。失败时留给用户手动处理，断线不能自动重发。
    if (draft(key) === text) saveDraft(key, '')
    if (error && !draft(id)) saveDraft(id, text)
    this.activity++
    this.update(id, {
      waiting: false,
      loading: false,
      error,
      local: error ? undefined : { ...local, reply },
    })
    if (!error) await this.load(id)
  }
}

// 历史页从旧到新排列。刷新与当前窗口没有交集时重新以最新页为准，避免中间缺页。
export function mergeTurns(current: Turn[], incoming: Turn[], older: boolean) {
  const index = incoming.length ? current.findIndex((t) => t.seq === incoming[0].seq) : -1
  if (!older)
    return { turns: [...current.slice(0, Math.max(0, index)), ...incoming], keptOlder: index > 0 }
  const seen = new Set(current.map((t) => t.seq))
  return { turns: [...incoming.filter((t) => !seen.has(t.seq)), ...current], keptOlder: false }
}
