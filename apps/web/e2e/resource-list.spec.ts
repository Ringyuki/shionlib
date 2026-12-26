import { expect, test, type Page } from '@playwright/test'

const listed = '/zh/game/5'
const unlisted = '/zh/game/1'
const manual = '【绿茶汉化组】E2E 人工汉化补丁 v1.2'

const patches = (page: Page) =>
  page.getByRole('list', { name: '补丁和全CG存档' }).getByRole('listitem')

test('lists what 鲲 Galgame 补丁 holds for a game with the page itself', async ({ page }) => {
  const first = await page.request.get(listed)
  expect(await first.text()).toContain('E2E AI 翻译补丁')
  await page.goto(listed)
  await expect(patches(page)).toHaveCount(5)
  await expect(patches(page).nth(0)).toContainText('E2E AI 翻译补丁')
  await expect(patches(page).nth(1)).toContainText('全CG存档')
  await expect(patches(page).nth(2)).toContainText(manual)
  await expect(patches(page).nth(4)).toContainText('E2E 修正补丁')

  for (const text of [
    '补丁',
    'Windows',
    '简中',
    '繁中',
    'patch-archive',
    '561 次下载',
    '850.34 MB',
  ]) {
    await expect(patches(page).nth(2)).toContainText(text)
  }
  const page_ = page.getByRole('link', { name: `在鲲 Galgame 补丁查看 ${manual}` })
  await expect(page_).toHaveAttribute('href', 'https://www.moyu.moe/resource/90051')
  await expect(page_).toHaveAttribute('target', '_blank')

  await expect(patches(page).nth(0)).toContainText('机器翻译')
  await expect(patches(page).nth(0)).toContainText('gemini-2.5-pro')
  await expect(page.getByRole('link', { name: '在鲲 Galgame 补丁查看 全CG存档' })).toHaveAttribute(
    'href',
    'https://www.moyu.moe/resource/90053',
  )
  await expect(page.getByRole('link', { name: '鲲 Galgame 补丁', exact: true })).toHaveAttribute(
    'href',
    'https://www.moyu.moe',
  )
})

test('shows only its own resources for a game the other site does not list', async ({ page }) => {
  await page.goto(unlisted)
  await expect(page.locator('#resource-1')).toBeVisible()
  await expect(page.getByText('补丁和全CG存档来自')).toHaveCount(0)
  await expect(page.getByRole('combobox', { name: '排序方式' })).toHaveCount(0)
})
