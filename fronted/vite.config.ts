import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 页面与代理配置共用一个开发入口。
export default defineConfig({ plugins: [react()] })
