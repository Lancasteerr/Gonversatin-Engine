import { useEffect, useRef, useState } from 'react'
import { Link, useMatch, useLocation } from 'react-router-dom'
import { api, type Summary } from '../api'
import { Conversations } from '../chat/session'
import s from './History.module.css'

// 按本地日历分组，避开夏令时导致的一天不等于 24 小时的问题。
function day(value: Date) {
  return Date.UTC(value.getFullYear(), value.getMonth(), value.getDate()) / 86400000
}
export function period(at: string, now = new Date()) {
  const days = day(now) - day(new Date(at))
  return days < 1 ? 'Today' : days === 1 ? 'Yesterday' : days <= 7 ? 'Previous 7 days' : 'Earlier'
}

function useHistoryList(activity: number) {
  const [rows, setRows] = useState<Summary[]>([])
  const [next, setNext] = useState<string>()
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)
  const [request, change] = useState<{ cursor?: string; activity: number }>({ activity })
  const end = useRef<HTMLDivElement>(null)

  // 活动变化时游标失效；重新读取首页，不额外发起一次初始化请求。
  const cursor = request.activity === activity ? request.cursor : undefined
  useEffect(() => {
    let current = true
    setBusy(true)
    setFailed(false)
    api
      .conversations(cursor)
      .then(
        (page) => {
          if (!current) return
          setNext(page.next_cursor)
          // 最近活动会让记录前移。刷新时回到第一页，续页按 ID 去重。
          setRows((old) =>
            cursor
              ? [...new Map([...old, ...page.items].map((row) => [row.id, row])).values()]
              : page.items,
          )
        },
        () => {
          if (current) setFailed(true)
        },
      )
      .finally(() => {
        if (current) setBusy(false)
      })
    return () => {
      current = false
    }
  }, [request, activity, cursor])
  useEffect(() => {
    if (!end.current || busy || failed || !next) return
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) change({ cursor: next, activity })
      },
      { root: end.current.parentElement, rootMargin: '0px 0px 80px' },
    )
    observer.observe(end.current)
    return () => observer.disconnect()
  }, [busy, failed, next, activity])
  return { rows, end, busy, failed, retry: () => change({ ...request }) }
}

export function History({ store }: { store: Conversations }) {
  const list = useHistoryList(store.activity)
  const { state, pathname } = useLocation()
  const active = useMatch('/chat/:id')?.params.id
  const pending = store.temporary()
  let previous = ''
  return (
    <div className={s.list} aria-label="Recent chats" role="navigation">
      {pending.map(([key, item]) => (
        <Link
          key={key}
          to="/"
          state={{ pending: key }}
          aria-current={pathname === '/' && state?.pending === key ? 'page' : undefined}
        >
          {item.local?.user || 'Unsent message'}
        </Link>
      ))}
      {list.rows.map((row) => {
        const group = period(row.updated_at)
        const show = previous !== group
        previous = group
        return (
          <div key={row.id}>
            {show && <h2>{group}</h2>}
            <Link
              title={row.title}
              to={'/chat/' + row.id}
              aria-current={active === row.id ? 'page' : undefined}
            >
              {row.title || 'New chat'}
            </Link>
          </div>
        )
      })}
      {list.busy && !list.rows.length && (
        <div role="status" aria-label="Loading history" className={s.loading} />
      )}
      {list.failed && (
        <div className="notice">
          Couldn’t load history.<button onClick={list.retry}>Try again</button>
        </div>
      )}
      <div ref={list.end} />
    </div>
  )
}
