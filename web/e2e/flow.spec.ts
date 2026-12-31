import { expect, test, type Page } from '@playwright/test'
import { testPhoto } from './photo.ts'

const TITLE = 'Mobile phone Samsung Galaxy A34 Black'
const DESCRIPTION = [
  'Item type: Mobile phone',
  'Brand: Samsung',
  'Model: Galaxy A34',
  'Color: Black',
  'Defect: Scratch on the bottom corner',
  'Storage capacity: 128 GB',
].join('\n')

function card(page: Page, label: string) {
  return page.locator('.claim').filter({ has: page.getByRole('heading', { name: label, exact: true }) })
}

// Windows puts \r\n on the clipboard.
async function clipboard(page: Page) {
  return (await page.evaluate(() => navigator.clipboard.readText())).replaceAll('\r\n', '\n')
}

test('upload, review, confirm, copy and start again', async ({ page, request, context }) => {
  // Stop before uploading anything if this is not the mock API.
  expect(await (await request.get('/healthz')).json()).toMatchObject({ aiMode: 'mock', db: 'ok' })
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])

  const sent: string[] = []
  page.on('request', (r) => {
    const { pathname } = new URL(r.url())
    // Not "includes": the dev server also serves source files under /src/api/.
    // /api/auth/ is excluded: the app checks for a session on every load, unrelated to this flow.
    // The marketplace is the landing page, so its search is left out as well.
    const unrelated = pathname.startsWith('/api/auth/') || pathname === '/api/market'
    if (pathname.startsWith('/api/') && !unrelated) sent.push(r.method())
  })

  await page.goto('/')
  await page.getByRole('button', { name: 'Sell', exact: true }).click()
  await page.getByLabel('Choose a photo').setInputFiles({ name: 'photo.png', mimeType: 'image/png', buffer: testPhoto() })
  await expect(page.getByRole('img', { name: 'Preview of the selected photo' })).toBeVisible()
  await page.getByRole('button', { name: 'Analyze photo' }).click()

  await expect(page.getByRole('heading', { name: 'Review the details' })).toBeVisible()
  const confirm = page.getByRole('button', { name: 'Confirm' })
  await expect(confirm).toBeDisabled()

  for (const label of ['Item type', 'Brand', 'Color', 'Defect']) {
    await card(page, label).getByRole('button', { name: 'Accept' }).click()
  }
  await card(page, 'Model').getByRole('button', { name: 'Edit' }).click()
  await card(page, 'Model').getByRole('textbox').fill('Galaxy A34')
  await card(page, 'Storage capacity').getByRole('button', { name: 'Add value' }).click()
  await card(page, 'Storage capacity').getByRole('textbox').fill('128 GB')
  for (const label of ['Working condition', 'Battery health', 'Authenticity', 'Age', 'Repair history']) {
    await expect(confirm).toBeDisabled()
    await card(page, label).getByRole('button', { name: 'Skip' }).click()
  }
  await expect(page.getByText('11 of 11 checked')).toBeVisible()
  await confirm.click()

  await expect(page.getByRole('heading', { name: 'Your listing is ready' })).toBeVisible()
  const texts = page.locator('.copy-text')
  await expect(texts.nth(0)).toHaveText(TITLE, { useInnerText: true })
  await expect(texts.nth(1)).toHaveText(DESCRIPTION, { useInnerText: true })

  await page.getByRole('button', { name: 'Copy title' }).click()
  await expect(page.getByText('Title copied.')).toBeVisible()
  expect(await clipboard(page)).toBe(TITLE)
  await page.getByRole('button', { name: 'Copy description' }).click()
  await expect(page.getByText('Description copied.')).toBeVisible()
  expect(await clipboard(page)).toBe(DESCRIPTION)

  await page.getByRole('button', { name: 'List another item' }).click()
  await expect(page.getByRole('heading', { name: 'Sell it with facts you checked' })).toBeVisible()
  await expect(page.getByText('No photo selected')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Analyze photo' })).toBeDisabled()

  // Exactly one create (POST) and one confirm (PUT). After that, the result page checks
  // ownership with a GET of its own (to decide whether to show the sell panel) -- fired once
  // or twice depending on whether React's StrictMode double-invokes the effect -- so only the
  // method is checked, not the count.
  expect(sent.slice(0, 2)).toEqual(['POST', 'PUT'])
  expect(sent.slice(2).every((method) => method === 'GET')).toBe(true)
})
