import { test, expect, turn } from './fixture'

// 使用大于 JS 安全整数范围的 ID，避免绑定在序列化时被截断。
const doll = { id: '7', conversation_id: '9007199254740993' }
const resetName = 'Reset conversation'

test('Violet 双主题、独立草稿、取消与确认重置', async ({ page, setup }) => {
  await setup()
  let current = doll
  let resets = 0
  await page.route('**/api/doll', (r) => r.fulfill({ json: current }))
  await page.route('**/api/doll/7/messages?*', (r) => {
    expect(new URL(r.request().url()).searchParams.get('conversation_id')).toBe(
      current.conversation_id,
    )
    return r.fulfill({ json: { items: current === doll ? [turn] : [] } })
  })
  await page.route('**/api/doll/7/reset', (r) => {
    expect(r.request().postDataJSON()).toEqual({ conversation_id: doll.conversation_id })
    resets++
    current = { id: '7', conversation_id: '45' }
    return r.fulfill({ json: current })
  })
  const field = page.locator('textarea')
  const reset = page.getByRole('button', { name: resetName, exact: true })
  const open = page.getByRole('link', { name: 'Violet', exact: true })
  await page.goto('/')
  await expect(page.locator('main > header')).toHaveText('Chat')
  await expect(reset).toHaveCount(0)
  await field.fill('普通草稿')
  await open.click()
  await expect(page).toHaveURL(/\/violet$/)
  await expect(field).toHaveAttribute('placeholder', 'Message Violet...')
  for (const mode of ['light', 'dark']) {
    if (mode === 'dark') {
      await page.getByRole('link', { name: 'Settings' }).click()
      await page.getByLabel('Dark', { exact: true }).check()
      await open.click()
    }
    await expect(page.locator('article strong')).toHaveText('Violet')
    await expect(page.locator('article p')).toHaveCount(2)
    await page.mouse.move(1, 1)
    await page.evaluate(() => document.fonts.ready)
    expect(await reset.boundingBox()).toEqual({ x: 1384, y: 11, width: 36, height: 36 })
    await expect(reset.locator('span')).toHaveCSS('width', '18px')
    await expect(reset).toHaveCSS(
      'color',
      mode === 'dark' ? 'rgb(242, 241, 239)' : 'rgb(41, 40, 38)',
    )
    // 两种对话共用紫色小花，只有 Violet 的回复使用气泡。
    await expect(page.locator('article .flower')).toHaveCSS('width', '32px')
    const bubble = page.locator('article p').first()
    await expect(bubble).toHaveCSS('border-radius', '18px')
    await expect(bubble).toHaveCSS('line-height', '26px')
    await expect(bubble).toHaveCSS(
      'background-color',
      mode === 'dark' ? 'rgb(51, 51, 51)' : 'rgb(236, 234, 229)',
    )
    expect(await bubble.boundingBox()).toMatchObject({ x: 504, y: 241, height: 50 })
    expect(await page.locator('form').boundingBox()).toEqual({
      x: 462,
      y: 743,
      width: 768,
      height: 108,
    })
    const dir = process.env.PREVIEW_DIR
    if (dir) await page.screenshot({ path: dir + '/violet-' + mode + '.png' })
  }
  await field.fill('助手草稿')
  await reset.click()
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(field).toHaveValue('助手草稿')
  expect(resets).toBe(0)
  await reset.click()
  await expect(page.getByRole('dialog')).toContainText('long-term memory')
  await page.getByRole('button', { name: 'Reset', exact: true }).click()
  await expect(field).toHaveValue('')
  await expect(page.locator('article')).toHaveCount(0)
  expect(resets).toBe(1)
  await page.reload()
  await expect(field).toBeEnabled()
  await expect(page.locator('article')).toHaveCount(0)
  await page.getByRole('link', { name: 'New chat' }).click()
  await expect(field).toHaveValue('普通草稿')
  await page.getByRole('link', { name: 'Weekend plans' }).click()
  await expect(page.locator('article strong')).toHaveText('Assistant')
  await expect(page.locator('article p').first()).toHaveCSS('background-color', 'rgba(0, 0, 0, 0)')
  await expect(reset).toHaveCount(0)
})

test('窄屏发送期间离开，返回后恢复 Violet 回复且普通历史不变', async ({ page, setup }) => {
  await setup()
  let finish!: () => void
  const pending = new Promise<void>((resolve) => {
    finish = resolve
  })
  let done = false
  await page.route('**/api/doll', (r) => r.fulfill({ json: doll }))
  await page.route('**/api/doll/7/messages?*', (r) =>
    r.fulfill({
      json: { items: done ? [{ ...turn, user: '仅助手可见', reply: '后台回复' }] : [] },
    }),
  )
  await page.route('**/api/doll/7/chat', async (r) => {
    expect(r.request().postDataJSON()).toEqual({
      conversation_id: doll.conversation_id,
      text: '仅助手可见',
    })
    await pending
    done = true
    await r.fulfill({ json: { conversation_id: doll.conversation_id, reply: '后台回复' } })
  })
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/violet')
  const field = page.locator('textarea')
  await field.fill('仅助手可见')
  await field.press('Enter')
  const reset = page.getByRole('button', { name: resetName })
  await expect(reset).toBeDisabled()
  await expect(reset).toBeInViewport()
  const panel = page.getByRole('button', { name: 'Toggle sidebar' })
  await panel.click()
  await page.getByRole('link', { name: 'New chat' }).click()
  await field.fill('另一页')
  const synced = page.waitForResponse((r) => r.url().includes('/api/doll/7/messages'))
  finish()
  await synced
  await expect(field).toHaveValue('另一页')
  await panel.click()
  await expect(page.getByRole('link', { name: '仅助手可见' })).toHaveCount(0)
  await page.getByRole('link', { name: 'Violet' }).click()
  await expect(page.getByText('后台回复')).toBeVisible()
  await expect(field).toHaveValue('')
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test('另一标签页已重置时，旧会话发送冲突后只同步一次，不转发原文', async ({ page, setup }) => {
  await setup()
  let sends = 0
  let current = doll
  await page.route('**/api/doll', (r) => r.fulfill({ json: current }))
  await page.route('**/api/doll/7/messages?*', (r) => {
    const id = new URL(r.request().url()).searchParams.get('conversation_id')
    return r.fulfill({ json: { items: [{ ...turn, user: id === '45' ? '新记录' : '旧记录' }] } })
  })
  await page.route('**/api/doll/7/chat', (r) => {
    sends++
    expect(r.request().postDataJSON().conversation_id).toBe(doll.conversation_id)
    return r.fulfill({ status: 409, json: {} })
  })
  await page.goto('/violet')
  await expect(page.getByText('旧记录')).toBeVisible()
  current = { id: '7', conversation_id: '45' }
  const field = page.locator('textarea')
  await field.fill('不要自动重发')
  await field.press('Enter')
  await expect(page.getByText('新记录')).toBeVisible()
  await expect(page.getByText('旧记录')).toHaveCount(0)
  await expect(page.getByText(/This conversation was reset/)).toBeVisible()
  await expect(field).toHaveValue('')
  expect(sends).toBe(1)
})
