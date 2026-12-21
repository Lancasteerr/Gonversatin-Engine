import { defineConfig } from '@playwright/test'

// 测试只连接独立的预览端口，浏览器用例自行提供固定数据。
export default defineConfig({
  testDir: 'tests',
  workers: 1,
  timeout: 25000,
  use: {
    baseURL: 'http://127.0.0.1:18734',
    channel: process.env.PW_CHANNEL,
    viewport: { width: 1440, height: 900 },
    timezoneId: 'UTC',
    colorScheme: 'light',
    screenshot: 'only-on-failure',
    actionTimeout: 6000,
  },
  webServer: {
    command: 'node node_modules/vite/bin/vite.js preview --port 18734 --strictPort',
    url: 'http://127.0.0.1:18734',
    reuseExistingServer: false,
  },
})
