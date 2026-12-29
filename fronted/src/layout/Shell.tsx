import { useEffect, useState, type ReactNode } from 'react'
import { useLocation } from 'react-router-dom'
import { Icon } from '../Icon'
import { Sidebar } from './Sidebar'
import s from './Shell.module.css'
const titles: Record<string, string> = {
  '/violet': 'Violet',
  '/memory': 'Memory',
  '/tools': 'Tools',
  '/settings': 'Settings',
}

export function Shell({
  history,
  children,
  violetAction,
}: {
  history?: ReactNode
  children: ReactNode
  violetAction: ReactNode
}) {
  const { pathname, key } = useLocation()
  const title = titles[pathname.toLowerCase().replace(/\/$/, '')] ?? 'Chat'
  const [open, toggle] = useState(() => innerWidth >= 1024)
  // 仅跨越布局断点时重置，普通缩放不覆盖用户操作。
  useEffect(() => {
    const wide = matchMedia('(min-width:1024px)')
    const update = () => toggle(wide.matches)
    wide.addEventListener('change', update)
    return () => wide.removeEventListener('change', update)
  }, [])
  useEffect(() => {
    if (innerWidth < 768) toggle(false)
  }, [key])
  return (
    <div
      className={s.shell}
      onKeyDown={(e) => {
        if (e.key === 'Escape') toggle(false)
      }}
    >
      <div hidden={!open} className={s.rail}>
        <button
          aria-label="Close navigation"
          className={s.backdrop}
          onClick={() => toggle(false)}
        />
        <Sidebar
          title={title}
          history={history}
          onChoose={() => {
            if (innerWidth < 768) toggle(false)
          }}
        />
      </div>
      <main className={s.main}>
        <header className={s.header}>
          <button
            className="iconButton"
            aria-expanded={open}
            aria-label="Toggle sidebar"
            onClick={() => toggle(!open)}
          >
            <Icon name="panel" size={18} />
          </button>
          {title}
          {title === 'Violet' && violetAction}
        </header>
        {children}
      </main>
    </div>
  )
}
