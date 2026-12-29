import { useLayoutEffect, useRef, useState } from 'react'
import type { Session } from './session'

interface Position {
  top: number
  bottom: boolean
  seq?: string
  offset?: number
}
// 使用相对消息的位置作为锚点。列表前插或行高变化后可恢复视口。
const positions = new Map<string, Position>()
// 重置可能在切回普通页面后完成，及时释放旧阅读锚点。
export function forgetPosition(key: string) {
  positions.delete(key)
}

export function useReading(id: string, session: Session, loadOlder: () => void) {
  const view = useRef<HTMLDivElement>(null)
  const [jump, showJump] = useState(false)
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
    if (
      view.current!.scrollTop < 90 &&
      session.cursor &&
      !session.loadError &&
      !session.loading &&
      !session.waiting
    )
      loadOlder()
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
  }, [id, session])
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
