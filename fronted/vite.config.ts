import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 浏览器与开发服务器同源，Gin 只接收指向回环地址的请求。
// 预览与开发共用代理，保留业务路径，允许完整的两分钟推理窗口。
const upstream = {
  target: process.env.GONVERSATION_PROXY || 'http://127.0.0.1:8080',
  changeOrigin: true,
  proxyTimeout: 180_000,
}
const local = {
  host: '127.0.0.1',
  proxy: { '/api': upstream, '/health': upstream },
}
export default defineConfig({ plugins: [react()], server: local, preview: local })
