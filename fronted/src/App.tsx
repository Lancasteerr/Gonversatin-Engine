import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { Shell } from './layout/Shell'
import { useTheme } from './theme'

// 路由只替换主内容，侧栏和主题在会话切换时保持挂载。
export function App() {
  useTheme()
  return (
    <BrowserRouter>
      <Shell>
        <Routes>
          <Route path="/" element={null} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Shell>
    </BrowserRouter>
  )
}
