import { test, expect, answer } from './fixture'

// 可选输出供人工逐张对照。验收尺寸用 CSS 像素，不依赖系统显示缩放。
test('桌面与窄屏画板、浅深主题和导航', async ({ page, setup }) => {
  await setup()
  const shot = async (name: string) => {
    await page.mouse.move(1, 1)
    await page.evaluate(() => document.fonts.ready)
    const dir = process.env.PREVIEW_DIR
    if (dir) await page.screenshot({ path: dir + '/' + name + '.png' })
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    ).toBeTruthy()
  }
  const nav = (name: string) => page.getByRole('link', { name, exact: true })
  const panel = page.getByRole('button', { name: 'Toggle sidebar' })
  await page.goto('/chat/1')
  await expect(page.getByText(answer)).toBeVisible()
  await expect(page.getByText('Engine connected')).toBeVisible()
  await expect(nav('Weekend plans')).toBeVisible()
  await shot('chatL')
  // 用画板中的实际坐标约束核心区域，文字栅格化差异单独目视核对。
  await expect(page.locator('aside')).toHaveCSS('width', '252px')
  await expect(page.locator('html')).toHaveCSS('background-color', 'rgb(250, 249, 246)')
  await expect(page.locator('form')).toHaveCSS('border-radius', '18px')
  expect(await page.locator('form').boundingBox()).toEqual({
    x: 462,
    y: 743,
    width: 768,
    height: 108,
  })
  await expect(page.locator('article .flower')).toHaveCSS('width', '32px')
  await expect(page.locator('article p').first()).toHaveCSS('font-size', '16px')
  await expect(page.locator('article p').first()).toHaveCSS('line-height', '28px')
  await panel.click()
  await expect(nav('Settings')).not.toBeVisible()
  await shot('collapse')
  await panel.click()
  await nav('New chat').click()
  await expect(page.getByText('Good evening.')).toBeVisible()
  await shot('newL')
  expect(await page.locator('section > .flower').boundingBox()).toEqual({
    x: 820,
    y: 273,
    width: 52,
    height: 52,
  })
  expect((await page.locator('form').boundingBox())?.y).toBe(425)
  for (const [name, detail] of [
    ['Memory', 'Preferences'],
    ['Tools', 'multiply'],
    ['Settings', 'qwen4-max'],
  ]) {
    await nav(name).click()
    await expect(page.getByText(detail)).toBeVisible()
    await shot(name)
  }
  await page.getByLabel('Dark', { exact: true }).check()
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await nav('New chat').click()
  await shot('newD')
  await nav("It's been a long day.").click()
  await expect(page.getByText(answer)).toBeVisible()
  await shot('chatD')
  await expect(page.locator('html')).toHaveCSS('background-color', 'rgb(28, 28, 28)')
  await nav('Settings').click()
  await page.getByLabel('System', { exact: true }).check()
  await page.goBack()
  await expect(page.getByText(answer)).toBeVisible()
  await page.setViewportSize({ width: 768, height: 1024 })
  await expect(nav('Memory')).not.toBeVisible()
  await panel.click()
  await expect(nav('Memory')).toBeVisible()
  await shot('tablet')
  await page.setViewportSize({ width: 1024, height: 768 })
  await expect(nav('Tools')).toBeVisible()
  await shot('landscape')
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(nav('Settings')).not.toBeVisible()
  await expect(page.locator('textarea')).toBeInViewport()
  await shot('mobile')
})
