import { test, expect, turn } from './fixture'

test('代码复制、工具记录与文本边界', async ({ page, setup }) => {
  await setup()
  // 在浏览器上下文内记录写入值，避免覆盖系统剪贴板或依赖平台换行符。
  await page.addInitScript(() => {
    let value = ''
    Object.defineProperty(navigator, 'clipboard', {
      value: {
        writeText: async (text: string) => {
          value = text
        },
        readText: async () => value,
      },
    })
  })
  const snippet = 'const result = 391'
  const reply = '## 结果\n\n~~~js\n' + snippet + '\n~~~\n\n![x](https://example.invalid/avatar.png)'
  const tools = ['succeeded', 'failed', 'unconfirmed'].map((status) => ({
    status,
    name: 'multiply',
  }))
  await page.route('**/api/conversations/1/messages', (r) =>
    r.fulfill({ json: { items: [{ ...turn, reply, tools }] } }),
  )
  await page.goto('/chat/1')
  await expect(page.getByText('Completed')).toBeHidden()
  await page.getByText('Used 3 tools').click()
  for (const s of ['Completed', 'Failed', 'Unconfirmed'])
    await expect(page.getByText(s)).toBeVisible()
  await expect(page.locator('article img')).toHaveCount(0)
  await page.getByLabel('Copy code').click()
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(snippet)
  await page.getByLabel('Copy reply').click()
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(reply)
})

test('纯文本错误可以重试，空记忆与连接故障彼此独立', async ({ page, setup }) => {
  await setup()
  await page.route('**/health', (r) => r.abort())
  await page.route('**/api/memory/snapshot', (r) =>
    r.fulfill({ status: 503, body: 'internal details' }),
  )
  await page.goto('/memory')
  await expect(page.getByText('Engine unavailable')).toBeVisible()
  await expect(page.getByText('internal details')).toHaveCount(0)
  await page.route('**/api/memory/snapshot', (r) => r.fulfill({ json: [] }))
  await page.getByText('Try again').click()
  await expect(page.getByText('No saved memories yet.')).toBeVisible()
})

test('等待中向上阅读，回复到达不抢滚动位置', async ({ page, setup }) => {
  await setup()
  const items = Array.from({ length: 14 }, (_, i) => ({ ...turn, seq: String(i + 1) }))
  let finish!: () => void
  const ready = new Promise<void>((resolve) => {
    finish = resolve
  })
  await page.route('**/api/conversations/1/messages', (r) => r.fulfill({ json: { items } }))
  await page.route('**/api/chat', async (r) => {
    await ready
    items.push({ ...turn, seq: '15', reply: '回复已到达' })
    await r.fulfill({ json: { conversation_id: '1', reply: '回复已到达' } })
  })
  await page.goto('/chat/1')
  const field = page.locator('textarea')
  await field.fill('继续')
  await field.press('Enter')
  await expect(page.getByText('Thinking…')).toBeVisible()
  const log = page.getByRole('log')
  await log.evaluate((el) => (el.scrollTop = 180))
  await expect(page.getByLabel('Jump to latest')).toBeVisible()
  finish()
  await expect(page.locator('[data-seq="15"]')).toBeAttached()
  await expect.poll(() => log.evaluate((el) => el.scrollTop)).toBe(180)
})
