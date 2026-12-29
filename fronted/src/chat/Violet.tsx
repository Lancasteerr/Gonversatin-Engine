import { useEffect, useSyncExternalStore } from 'react'
import { Composer } from './Composer'
import { Transcript } from './Transcript'
import type { VioletSession } from './violetSession'
import s from './Chat.module.css'

// 直接进入唯一的助手会话。切换绑定时重建输入框和消息视口。
export function Violet({ store, limit }: { store: VioletSession; limit: number }) {
  const session = useSyncExternalStore(store.subscribe, store.snapshot)
  useEffect(() => {
    void store.load()
  }, [store])

  return (
    <div className={s.chat} key={store.key}>
      <Transcript violet id={store.key} session={session} load={(older) => store.load(older)} />
      <div className={s.dock}>
        <Composer
          violet
          id={store.key}
          limit={limit}
          waiting={!!session.waiting}
          disabled={!session.loaded || !!session.resetting}
          onSend={(text) => store.send(text)}
        />
      </div>
      <footer>Powered by Gonversation Engine</footer>
    </div>
  )
}
