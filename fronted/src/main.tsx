import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

// 页面根节点由入口 HTML 提供。
createRoot(document.getElementById('root')!).render(
  <StrictMode>Gonversation</StrictMode>,
)
