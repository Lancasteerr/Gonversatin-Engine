import { useLayoutEffect, useRef, useState } from 'react'
import { Icon } from '../Icon'
import { draft, saveDraft, byteLength } from './draft'
import s from './Composer.module.css'

interface Props {
  id: string
  violet?: boolean
  limit: number
  waiting: boolean
  disabled: boolean
  onSend: (text: string) => void
}

export function Composer({ violet = false, id, limit, waiting, disabled, onSend }: Props) {
  // 普通对话与个人助手共用输入行为，提示文字随页面切换。
  const label = violet ? 'Message Violet' : 'Message'
  const input = useRef<HTMLTextAreaElement>(null)
  const [value, set] = useState(() => (waiting ? '' : draft(id)))
  const remaining = limit - byteLength(value)
  const blocked = waiting || disabled || remaining < 0 || !value.trim() || value.includes('\0')

  useLayoutEffect(() => {
    if (!waiting) set(draft(id))
  }, [id, waiting])

  // 文本宽度变化时也要重新测量，避免平板展开侧栏后遮住换行。
  useLayoutEffect(() => {
    const field = input.current!
    const resize = () => {
      field.style.height = 'auto'
      field.style.height = field.scrollHeight + 'px'
    }
    resize()
    const observer = new ResizeObserver(resize)
    observer.observe(field.parentElement!)
    return () => observer.disconnect()
  }, [value])

  function submit() {
    if (blocked) return
    onSend(value)
    set('')
  }

  return (
    <form
      className={s.composer}
      data-invalid={remaining < 0}
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
    >
      <textarea
        ref={input}
        value={value}
        disabled={waiting || disabled}
        rows={1}
        aria-label={label}
        placeholder={
          waiting ? (violet ? 'Waiting for Violet…' : 'Waiting for a reply…') : label + '...'
        }
        onChange={(e) => {
          set(e.target.value)
          saveDraft(id, e.target.value)
        }}
        onKeyDown={(e) => {
          // 兼容部分浏览器在中文选词结束时提前结束 composition 的情况。
          if (
            e.key !== 'Enter' ||
            e.shiftKey ||
            e.nativeEvent.isComposing ||
            e.nativeEvent.keyCode === 229
          )
            return
          e.preventDefault()
          if (!e.repeat) submit()
        }}
      />
      <div className={s.controls}>
        <span aria-live="polite">
          {remaining < 0
            ? 'Message too long. Shorten it to send.'
            : remaining <= Math.min(limit * 0.1, 256)
              ? remaining + ' bytes left'
              : ''}
        </span>
        <button type="submit" aria-label="Send message" disabled={blocked}>
          <Icon name="send" />
        </button>
      </div>
    </form>
  )
}
