import { useLayoutEffect, useRef, useState } from 'react'
import type { Conversations } from './session'

interface Position {
  top: number
  bottom: boolean
  seq?: string
  offset?: number
}
// 使用相对消息的位置作为锚点。列表前插或行高变化后可恢复视口。
const positions = new Map<string, Position>()
export function useReading(store: Conversations, id: string) {
  const view = useRef<HTMLDivElement>(null)
  const [jump, showJump] = useState(false)
  const session = store.get(id)
  const sent = useRef(!!positions.get(id) && !!session.waiting)

  function remember() {
    const el = view.current!
    const top = el.scrollTop
    const bottom = el.scrollHeight - el.clientHeight - top < 36
    const first = bottom
      ? undefined
      : Array.from(el.querySelectorAll<HTMLElement>('article[data-seq]')).find(
          (node) => node.offsetTop + node.offsetHeight > top,
        )
    positions.set(id, {
      top,
      bottom,
      seq: first?.dataset.seq,
      offset: first ? first.offsetTop - top : 0,
    })
    showJump(!bottom)
  }
  function earlier() {
    const state = store.get(id)
    if (
      view.current!.scrollTop < 90 &&
      state.cursor &&
      !state.loadError &&
      !state.loading &&
      !state.waiting
    )
      void store.load(id, true)
  }
  useLayoutEffect(() => {
    const el = view.current!
    if (!session.loaded && !session.local) return
    const pos = positions.get(id)
    const anchor = pos?.seq
      ? el.querySelector<HTMLElement>('article[data-seq="' + pos.seq + '"]')
      : null
    if (!pos || pos.bottom || (session.waiting && !sent.current)) el.scrollTop = el.scrollHeight
    else el.scrollTop = anchor ? anchor.offsetTop - (pos.offset ?? 0) : pos.top
    sent.current = !!session.waiting
    remember()
    earlier()
  }, [id, session, store])
  // 调整侧栏或输入框高度时，仍在底部的用户继续看最新一条。
  useLayoutEffect(() => {
    const el = view.current!
    const observer = new ResizeObserver(() => {
      if (positions.get(id)?.bottom) el.scrollTop = el.scrollHeight
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [id])
  return {
    view,
    jump,
    scroll: () => {
      remember()
      earlier()
    },
    bottom: () => {
      view.current!.scrollTop = view.current!.scrollHeight
      remember()
    },
  }
}
