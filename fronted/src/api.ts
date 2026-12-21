// 保留十进制字符串，避免浏览器对 PostgreSQL bigint 做有损转换。
export interface Summary {
  id: string
  title: string
  updated_at: string
}
export interface ToolResult {
  name: string
  status: 'succeeded' | 'failed' | 'unconfirmed'
}
export interface Turn {
  seq: string
  created_at: string
  user: string
  reply: string | null
  tools?: ToolResult[]
}
export interface Settings {
  model: string
  timezone: string
  input_bytes: number
}
interface Page<T> {
  items: T[]
  next_cursor?: string
}
interface ChatReply {
  conversation_id: string
  reply: string
}
interface Tool {
  name: string
  description: string
}

export class WebError extends Error {
  constructor(
    readonly status: number,
    readonly conversationId?: string,
  ) {
    super('HTTP ' + status)
  }
}

// Gin 的路由错误可能是纯文本。只提取结构化会话 ID，不向页面转发底层错误。
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, init)
  if (!response.ok) {
    const detail = await response.json().catch(() => null)
    throw new WebError(response.status, detail?.conversation_id)
  }
  return response.json()
}

function page(path: string, cursor?: string) {
  return cursor ? path + '?cursor=' + encodeURIComponent(cursor) : path
}

// 只读请求可取消，POST 只由发送动作触发，不自动重试。
export const api = {
  health: (signal?: AbortSignal) => request<{ status: string }>('/health', { signal }),
  settings: () => request<Settings>('/api/settings'),
  tools: () => request<Tool[]>('/api/tools'),
  memory: () => request<unknown[]>('/api/memory/snapshot'),
  conversations: (cursor?: string) => request<Page<Summary>>(page('/api/conversations', cursor)),
  history: (id: string, cursor?: string) =>
    request<Page<Turn>>(page('/api/conversations/' + encodeURIComponent(id) + '/messages', cursor)),
  send: (text: string, id?: string) =>
    request<ChatReply>('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ text, conversation_id: id }),
    }),
}
