import { test, expect, turn, intro, at } from './fixture'

// 手动控制两条响应的完成顺序，避免用定时器模拟网络延迟。
test('并发首发时不切走当前会话，刷新后草稿仍按会话隔离', async ({ page, setup }) => {
  await setup()
  let finish!: () => void
  const a = new Promise<void>((resolve) => {
    finish = resolve
  })
  const sent: string[] = []
  await page.route('**/api/chat', async (r) => {
    const { text, conversation_id } = r.request().postDataJSON()
    expect(conversation_id).toBeUndefined()
    sent.push(text)
    if (text === 'A') await a
    await r.fulfill({ json: { conversation_id: text === 'A' ? '1' : '2', reply: '回答' + text } })
  })
  await page.route('**/api/conversations/*/messages', (r) => {
    const user = r.request().url().includes('/1/') ? 'A' : 'B'
    return r.fulfill({ json: { items: [{ ...turn, user, reply: '回答' + user }] } })
  })
  await page.goto('/')
  const field = page.locator('textarea')
  await field.fill('A')
  await field.press('Enter')
  await expect(field).toBeDisabled()
  await page.getByText('New chat', { exact: true }).click()
  await field.fill('B')
  await field.press('Enter')
  await expect(page).toHaveURL(/chat\/2$/)
  await expect(page.getByText('回答B')).toBeVisible()
  await field.fill('草稿 B')
  finish()
  await expect(page.getByRole('link', { name: 'A', exact: true })).toHaveCount(0)
  await expect(page).toHaveURL(/chat\/2$/)
  await expect(field).toHaveValue('草稿 B')
  await page.getByRole('link', { name: intro }).click()
  await expect(page.getByText('回答A')).toBeVisible()
  await field.fill('草稿 A')
  await page.reload()
  await expect(field).toHaveValue('草稿 A')
  await page.goBack()
  await expect(field).toHaveValue('草稿 B')
  expect(sent).toEqual(['A', 'B'])
})

test('中文输入、换行、字节上限与刷新后手动恢复', async ({ page, setup }) => {
  await setup()
  let submitted = 0,
    reads = 0
  await page.route('**/api/chat', (r) => {
    submitted++
    return r.abort()
  })
  await page.route('**/api/conversations/1/messages', (r) => {
    reads++
    return r.fulfill({ json: { items: [{ ...turn, reply: reads === 1 ? null : '完成' }] } })
  })
  await page.goto('/chat/1')
  const field = page.locator('textarea')
  await expect(page.getByText('No reply yet.', { exact: false })).toBeVisible()
  await page.getByText('Refresh').click()
  await expect(page.getByText('完成')).toBeVisible()
  await field.fill('好'.repeat(1366))
  await expect(page.getByRole('button', { name: 'Send message' })).toBeDisabled()
  await field.fill('中文')
  await field.dispatchEvent('keydown', { key: 'Enter', isComposing: true })
  await field.press('Shift+Enter')
  await expect(field).toHaveValue('中文\n')
  await field.press('Enter')
  await expect(page.getByText(/Connection lost/)).toBeVisible()
  await page.getByText('Refresh').click()
  await expect(page.getByText(/Connection lost/)).toHaveCount(0)
  expect(submitted).toBe(1)
})

test('历史前插保持阅读锚点，切回仍可回到底部', async ({ page, setup }) => {
  await setup()
  const entries = Array.from({ length: 40 }, (_, i) => ({
    ...turn,
    seq: String(i + 1),
    user: 'question ' + (i + 1),
  }))
  await page.route('**/api/conversations/1/messages*', (r) => {
    const earlier = r.request().url().includes('cursor=21')
    return r.fulfill({
      json: earlier
        ? { items: entries.slice(0, 20) }
        : { items: entries.slice(20), next_cursor: '21' },
    })
  })
  await page.goto('/chat/1')
  const log = page.getByRole('log')
  await expect(log.locator('article')).toHaveCount(20)
  const target = log.locator('[data-seq="21"]')
  const y = await log.evaluate((el) => {
    el.scrollTop = 42
    return el.querySelector('article')!.getBoundingClientRect().top
  })
  await expect(log.locator('article')).toHaveCount(40)
  await expect.poll(async () => Math.round((await target.boundingBox())!.y)).toBe(Math.round(y))
  await page.getByRole('link', { name: 'Tools' }).click()
  await page.goBack()
  await expect.poll(async () => Math.round((await target.boundingBox())!.y)).toBe(Math.round(y))
  await page.getByLabel('Jump to latest').click()
  await expect(log.locator('[data-seq="40"]')).toBeInViewport()
})

test('侧栏滚到末尾按游标读取第二页', async ({ page, setup }) => {
  await setup()
  const items = Array.from({ length: 22 }, (_, i) => ({
    title: 'Conversation ' + i,
    id: String(i + 1),
    updated_at: at,
  }))
  await page.route('**/api/conversations*', (r) =>
    r.fulfill({
      json: r.request().url().includes('?cursor=next')
        ? { items: items.slice(20) }
        : { items: items.slice(0, 20), next_cursor: 'next' },
    }),
  )
  await page.goto('/')
  const nav = page.getByRole('navigation', { name: 'Recent chats' })
  await expect(nav.getByRole('link')).toHaveCount(20)
  await nav.evaluate((el) => (el.scrollTop = el.scrollHeight))
  await expect(nav.getByRole('link')).toHaveCount(22)
})
