import { useState, useSyncExternalStore } from 'react'
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { Shell } from './layout/Shell'
import { useTheme } from './theme'
import { useResource } from './useResource'
import { api } from './api'
import { History } from './layout/History'
import { Settings } from './workspace/Settings'
import { Memory, Tools } from './workspace/Workspace'
import { Reset } from './chat/Reset'
import { forgetPosition } from './chat/useReading'
import { Violet } from './chat/Violet'
import { VioletSession } from './chat/violetSession'
import { Chat } from './chat/Chat'
import { Conversations } from './chat/session'

// 会话状态位于路由之上，切换页面不会取消其他会话的请求。
export function App() {
  const appearance = useTheme()
  const settings = useResource(api.settings)
  const [store] = useState(() => new Conversations())
  const [violet] = useState(() => new VioletSession(forgetPosition))
  const limit = settings.data?.input_bytes ?? 4096
  useSyncExternalStore(store.subscribe, store.snapshot)
  const chat = <Chat store={store} limit={limit} />
  return (
    <BrowserRouter>
      <Shell violetAction={<Reset store={violet} />} history={<History store={store} />}>
        <Routes>
          <Route path="/" element={chat} />
          <Route path="/chat/:id" element={chat} />
          <Route path="/violet" element={<Violet store={violet} limit={limit} />} />
          <Route path="/memory" element={<Memory />} />
          <Route path="/tools" element={<Tools />} />
          <Route path="/settings" element={<Settings {...appearance} settings={settings} />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Shell>
    </BrowserRouter>
  )
}
