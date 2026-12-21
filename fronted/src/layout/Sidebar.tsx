import { useEffect, useState, type ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { api } from '../api'
import { Icon } from '../Icon'
import s from './Shell.module.css'

// 探活仅表示本机 Web 服务可达，页面重新联网或点击时再检查。
function Connection() {
  const [state, set] = useState('Checking connection')
  const [retry, check] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    const again = () => check((n) => n + 1)
    set('Checking connection')
    api.health(AbortSignal.any([controller.signal, AbortSignal.timeout(5000)])).then(
      (data) => {
        if (!controller.signal.aborted)
          set(data.status === 'ok' ? 'Engine connected' : 'Engine unavailable')
      },
      () => {
        if (!controller.signal.aborted) set('Engine unavailable')
      },
    )
    window.addEventListener('online', again)
    return () => {
      controller.abort()
      window.removeEventListener('online', again)
    }
  }, [retry])
  return (
    <button
      className={s.connection}
      onClick={() => check((n) => n + 1)}
      title="Check again"
      aria-live="polite"
    >
      <span data-status={state} />
      {state}
      {state === 'Engine unavailable' && <Icon name="refresh" size={14} />}
    </button>
  )
}

interface Props {
  title: string
  history: ReactNode
  onChoose: () => void
}
export function Sidebar({ title, history, onChoose }: Props) {
  const location = useLocation()
  // 从辅助页点击 Chats 时回到最近对话；New chat 始终打开空白页。
  const [last, setLast] = useState({ pathname: '/', state: null })
  useEffect(() => {
    if (title === 'Violet') setLast({ pathname: location.pathname, state: location.state })
  }, [title, location])
  const link = (label: string, path: string, icon: string, active = false) => (
    <Link
      to={path}
      state={label === 'Chats' ? last.state : null}
      onClick={onChoose}
      className={s.link}
      aria-current={active ? 'page' : undefined}
    >
      <Icon name={icon} />
      {label}
    </Link>
  )
  return (
    <aside className={s.sidebar} id="navigation">
      <div className={s.brand}>
        <Icon name="orbit" size={24} />
        <div>
          <strong>Gonversation</strong>
          <p>Personal workspace</p>
        </div>
      </div>
      <div className={s.newChat}>{link('New chat', '/', 'plus')}</div>
      <nav aria-label="Workspace">
        {link('Chats', last.pathname, 'chats', title === 'Violet')}
        {link('Memory', '/memory', 'memory', title === 'Memory')}
        {link('Tools', '/tools', 'tools', title === 'Tools')}
      </nav>
      <div className={s.history}>{history}</div>
      {link('Settings', '/settings', 'settings', title === 'Settings')}
      <Connection />
    </aside>
  )
}
