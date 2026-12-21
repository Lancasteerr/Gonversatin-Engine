import { test as base, expect, type Route } from '@playwright/test'

// 固定 Figma 示例内容。未声明的接口一律拦截，测试不会写入本机聊天库。
export const at = '2026-12-20T23:16:00Z'
export const intro = "It's been a long day."
export const answer =
  'Welcome back, Rin.\n\nWould you like to tell me about your day? We have plenty of time.'
export const turn = { user: intro, created_at: at, reply: answer, seq: '1' }
const titles = [intro, 'About our project', 'Weekend plans', 'Something to remember']
export const items = titles.map((title, i) => ({
  title,
  id: String(i + 1),
  updated_at: i < 2 ? at : '2026-12-17T17:31:00Z',
}))

export const test = base.extend<{ setup: () => Promise<void> }>({
  setup: async ({ page }, use) => {
    await use(async () => {
      await page.clock.setFixedTime(new Date(at))
      await page.route('**/health', (r) => r.fulfill({ json: { status: 'ok' } }))
      await page.route('**/api/**', async (r: Route) => {
        const { pathname } = new URL(r.request().url())
        if (pathname === '/api/settings')
          return r.fulfill({ json: { model: 'qwen4-max', timezone: 'UTC', input_bytes: 4096 } })
        if (pathname === '/api/tools')
          return r.fulfill({
            json: [{ name: 'multiply', description: '计算两个 32 位整数的乘积。' }],
          })
        if (pathname === '/api/memory/snapshot')
          return r.fulfill({
            json: [
              {
                id: 'a',
                title: 'Preferences',
                children: [
                  { id: 'b', title: 'Reading', content: 'Rin enjoys short stories before bed.' },
                  {
                    id: 'c',
                    title: 'Weekends',
                    content: 'Rin likes to take long walks on Sundays.',
                  },
                ],
              },
            ],
          })
        if (pathname === '/api/conversations') return r.fulfill({ json: { items } })
        if (pathname.endsWith('/messages')) return r.fulfill({ json: { items: [turn] } })
        return r.abort()
      })
    })
  },
})
export { expect }
