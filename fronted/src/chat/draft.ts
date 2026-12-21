// 草稿只属于当前标签页。新对话发送后给它独立键，避免覆盖下一条新对话。
const key = (id: string) => 'draft:' + id

export function draft(id: string) {
  return sessionStorage.getItem(key(id)) ?? ''
}
export function saveDraft(id: string, value: string) {
  if (value) sessionStorage.setItem(key(id), value)
  else sessionStorage.removeItem(key(id))
}

export function byteLength(text: string) {
  return new TextEncoder().encode(text).byteLength
}
