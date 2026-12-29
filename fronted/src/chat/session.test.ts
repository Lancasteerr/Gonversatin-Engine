import { describe, it, expect, vi, afterEach } from 'vitest'
import { api, WebError, type Turn } from '../api'
import { VioletSession } from './violetSession'
import { Conversations, mergeTurns } from './session'
import { byteLength, draft, saveDraft } from './draft'

const row = (seq: string, reply: string | null = null): Turn => ({
  seq,
  reply,
  user: '问题',
  created_at: '2026-12-20T12:00:00Z',
})

// 内存替代浏览器存储，逐条检查接口乱序和单会话锁定。
function setup() {
  const cache = new Map<string, string>()
  vi.stubGlobal('sessionStorage', {
    getItem: (k: string) => cache.get(k),
    setItem: (k: string, v: string) => cache.set(k, v),
    removeItem: (k: string) => cache.delete(k),
  })
  return new Conversations()
}
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('消息与历史', () => {
  it('按编码后的字节数限制中文和表情', () => {
    expect(byteLength('A好🌸')).toBe(8)
  })
  it('上页去重，最新页替换重叠的未完成轮次', () => {
    const old = [row('5'), row('8')]
    const turns = mergeTurns(old, [row('1'), row('5')], true).turns
    expect(turns.map((x) => x.seq)).toEqual(['1', '5', '8'])
    expect(mergeTurns(turns, [row('8', '完成')], false)).toEqual({
      turns: [row('1'), row('5'), row('8', '完成')],
      keptOlder: true,
    })
  })
  it('同一会话连续点击不重复提交，后台成功不清除其他草稿', async () => {
    const store = setup()
    saveDraft('1', '首条')
    saveDraft('2', '第二条')
    const post = vi.spyOn(api, 'send').mockResolvedValue({ conversation_id: '1', reply: '收到' })
    vi.spyOn(api, 'history').mockResolvedValue({ items: [row('1', '收到')] })
    await Promise.all([store.send('1', '首条'), store.send('1', '首条')])
    expect(post).toHaveBeenCalledTimes(1)
    expect(draft('1')).toBe('')
    expect(draft('2')).toBe('第二条')
    expect(store.get('1').turns).toHaveLength(1)
  })
  it('请求超时返回的会话 ID 可用于恢复，不自动重发', async () => {
    const store = setup()
    const post = vi.spyOn(api, 'send').mockRejectedValue(new WebError(504, '9007199254740993'))
    await store.send('local', '测试')
    const id = store.resolved('local')!
    expect(id).toBe('9007199254740993')
    expect(store.get(id).error).toContain('timed out')
    expect(post).toHaveBeenCalledTimes(1)
  })
  it('历史同步失败仍保留请求返回的正文', async () => {
    const store = setup()
    vi.spyOn(api, 'send').mockResolvedValue({ conversation_id: '10', reply: '完成' })
    vi.spyOn(api, 'history').mockRejectedValue(new Error('offline'))
    await store.send('local', '内容')
    expect(store.get('10').local?.reply).toBe('完成')
    expect(store.get('10').loadError).toBeTruthy()
  })
})

describe('Violet 独立会话', () => {
  it('发送冲突时重新读取当前身份，旧草稿不带入新会话', async () => {
    setup()
    const store = new VioletSession()
    const doll = { id: '7', conversation_id: '9007199254740993' }
    vi.spyOn(api, 'doll')
      .mockResolvedValueOnce(doll)
      .mockResolvedValue({ ...doll, conversation_id: '45' })
    vi.spyOn(api, 'dollHistory').mockResolvedValue({ items: [] })
    const send = vi.spyOn(api, 'dollSend').mockRejectedValue(new WebError(409))
    await store.load()
    const old = store.key
    saveDraft(old, '旧草稿')
    await Promise.all([store.send('旧草稿'), store.send('旧草稿')])
    expect(send).toHaveBeenCalledTimes(1)
    expect(send).toHaveBeenCalledWith(doll, '旧草稿')
    expect(store.key).toBe('violet:45')
    expect(draft(old)).toBe('')
  })
})
