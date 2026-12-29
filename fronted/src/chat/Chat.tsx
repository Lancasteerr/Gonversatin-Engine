import { useEffect } from 'react'
import { Navigate, useLocation, useNavigate, useParams } from 'react-router-dom'
import { Icon } from '../Icon'
import { Composer } from './Composer'
import { Conversations, isSaved, freshKey } from './session'
import { Transcript } from './Transcript'
import s from './Chat.module.css'

function greeting() {
  const hour = new Date().getHours()
  return hour < 12 ? 'Good morning.' : hour < 18 ? 'Good afternoon.' : 'Good evening.'
}

// 临时地址只保留在当前浏览记录中。离开后收到的回复不会触发全局跳转。
export function Chat({ store, limit }: { store: Conversations; limit: number }) {
  const { id } = useParams()
  const { state } = useLocation()
  const navigate = useNavigate()
  const key: string = id ?? state?.pending ?? 'new'
  const resolved = store.resolved(key)
  const session = store.get(key)
  const blank = key === 'new'
  useEffect(() => {
    // 再次进入时更新一次历史，保留已有消息和阅读锚点。等待中由发送逻辑负责同步。
    if (id && !store.get(id).error && !store.get(id).local) void store.load(id)
  }, [store, id])
  if (resolved) return <Navigate to={'/chat/' + resolved} replace />
  if (id && !isSaved(id)) return <Navigate to="/" replace />
  function send(value: string) {
    const target = blank ? freshKey() : key
    if (blank) navigate('/', { replace: true, state: { pending: target } })
    void store.send(target, value)
  }
  const composer = (
    <Composer
      key={key}
      id={key}
      onSend={send}
      limit={limit}
      disabled={!!id && !session.loaded && !session.local}
      waiting={!!session.waiting}
    />
  )
  return (
    <div className={s.chat}>
      {blank ? (
        <section className={s.welcome}>
          <Icon name="chats" size={52} />
          <h1>{greeting()}</h1>
          {composer}
        </section>
      ) : (
        <>
          <Transcript
            key={key}
            id={key}
            session={session}
            load={(older) => store.load(key, older)}
            refreshList={isSaved(key) ? undefined : store.refreshList}
          />
          <div className={s.dock}>{composer}</div>
        </>
      )}
      <footer>Powered by Gonversation Engine</footer>
    </div>
  )
}
