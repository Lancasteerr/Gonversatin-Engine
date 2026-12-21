import { useState, useEffect } from 'react'
import { Icon } from './Icon'

// 同一复制反馈用于消息、代码和记忆快照；失败时仍可手工选择文字。
export function Copy({
  value,
  label = 'Copy',
  showLabel = false,
}: {
  value: string
  label?: string
  showLabel?: boolean
}) {
  const [feedback, set] = useState('')
  useEffect(() => {
    if (!feedback) return
    const timer = setTimeout(() => set(''), 1800)
    return () => clearTimeout(timer)
  }, [feedback])
  async function copy() {
    try {
      await navigator.clipboard.writeText(value)
      set('Copied')
    } catch {
      set('Copy failed')
    }
  }
  return (
    <button
      className={showLabel || feedback ? 'action' : 'iconButton'}
      title={feedback || label}
      aria-label={feedback || label}
      onClick={copy}
    >
      <Icon name="copy" size={16} />
      {feedback || (showLabel && label)}
    </button>
  )
}
