import { expect, test, type Page } from '@playwright/test'
import { testPhoto } from './photo.ts'

const TITLE = 'Mobile phone Samsung Galaxy A54 Black'

function tab(page: Page, name: 'Marketplace' | 'Sell' | 'Profile') {
  return page.getByRole('navigation', { name: 'Main' }).getByRole('button', { name, exact: true })
}

function heading(page: Page, name: string) {
  return page.getByRole('heading', { name, exact: true })
}

test('every header item works from the login page', async ({ page }) => {
  await page.goto('/')
  await expect(heading(page, 'Marketplace')).toBeVisible()
  await expect(tab(page, 'Marketplace')).toHaveAttribute('aria-current', 'page')
  await expect(page.getByRole('button', { name: 'Back', exact: true })).toHaveCount(0)

  const login = page.getByRole('banner').getByRole('button', { name: 'Log in' })
  for (const [name, title] of [
    ['Marketplace', 'Marketplace'],
    ['Sell', 'Sell it with facts you checked'],
    // Logged out, Profile is the login panel itself.
    ['Profile', 'Log in'],
  ] as const) {
    await login.click()
    await expect(heading(page, 'Log in')).toBeVisible()
    await tab(page, name).click()
    await expect(heading(page, title)).toBeVisible()
    await expect(tab(page, name)).toHaveAttribute('aria-current', 'page')
  }
})

test('keeps a draft across tabs and shows a published item without reloading', async ({ page }) => {
  await page.goto('/')
  await page.evaluate(() => Object.assign(window, { notReloaded: true }))

  await tab(page, 'Profile').click()
  await page.getByRole('button', { name: 'Register' }).click()
  await page.getByLabel('Email').fill(`tabs-${Date.now()}@example.com`)
  await page.getByLabel('Display name').fill('Tab Tester')
  await page.getByLabel('Password').fill('e2e-test-123')
  await page.getByRole('button', { name: 'Create account' }).click()
  await expect(heading(page, 'Tab Tester')).toBeVisible()

  await tab(page, 'Sell').click()
  await page.getByLabel('Choose a photo').setInputFiles({ name: 'photo.png', mimeType: 'image/png', buffer: testPhoto() })
  await page.getByRole('button', { name: 'Analyze photo' }).click()
  await expect(heading(page, 'Review the details')).toBeVisible()

  const accept = page.getByRole('button', { name: 'Accept' })
  await accept.first().click()
  await tab(page, 'Marketplace').click()
  await expect(heading(page, 'Review the details')).toBeHidden()
  await tab(page, 'Sell').click()
  await expect(page.getByText('1 of 11 checked')).toBeVisible()

  // The first claim is already accepted. Unknown ones have no Accept button and are skipped.
  for (const claim of (await page.locator('.claim').all()).slice(1)) {
    const hasValue = await claim.getByRole('button', { name: 'Accept' }).count()
    await claim.getByRole('button', { name: hasValue ? 'Accept' : 'Skip' }).click()
  }
  await page.getByRole('button', { name: 'Confirm' }).click()
  await expect(heading(page, 'Your listing is ready')).toBeVisible()

  // Publish from Profile: the Sell tab, still open behind it, has to catch up.
  await tab(page, 'Profile').click()
  const card = page.locator('.my-card').filter({ hasText: TITLE })
  await expect(card.getByText('Not published')).toBeVisible()
  await card.getByRole('spinbutton').fill('1234')
  await card.getByRole('button', { name: 'Publish' }).click()
  await expect(card.getByText('Published', { exact: true })).toBeVisible()

  await tab(page, 'Sell').click()
  await expect(page.getByText('Listed at 1,234 THB')).toBeVisible()
  await expect(page.getByRole('spinbutton')).toHaveValue('1234')

  await tab(page, 'Marketplace').click()
  const published = page.getByRole('button', { name: `${TITLE} 1,234 THB` })
  await expect(published.first()).toBeVisible()
  await published.first().click()
  await expect(page.getByRole('button', { name: 'Back to marketplace' })).toBeVisible()
  await tab(page, 'Marketplace').click()
  await expect(heading(page, 'Marketplace')).toBeVisible()

  expect(await page.evaluate(() => 'notReloaded' in window)).toBe(true)
})

async function register(page: Page, name: string) {
  await tab(page, 'Profile').click()
  await page.getByRole('button', { name: 'Register' }).click()
  await page.getByLabel('Email').fill(`leaving-${Date.now()}@example.com`)
  await page.getByLabel('Display name').fill(name)
  await page.getByLabel('Password').fill('e2e-test-123')
  await page.getByRole('button', { name: 'Create account' }).click()
  await expect(heading(page, name)).toBeVisible()
}

async function expectEmptySellTab(page: Page) {
  await tab(page, 'Sell').click()
  await expect(page.getByText('No photo selected')).toBeVisible()
  await expect(page.getByRole('img', { name: 'Preview of the selected photo' })).toHaveCount(0)
  await expect(page.getByText(TITLE)).toHaveCount(0)
}

test('logging out clears the Sell tab', async ({ page }) => {
  await page.goto('/')
  await register(page, 'Leaving Seller')
  await tab(page, 'Sell').click()
  await page.getByLabel('Choose a photo').setInputFiles({ name: 'photo.png', mimeType: 'image/png', buffer: testPhoto() })
  await page.getByRole('button', { name: 'Analyze photo' }).click()
  await expect(heading(page, 'Review the details')).toBeVisible()
  for (const claim of await page.locator('.claim').all()) {
    const hasValue = await claim.getByRole('button', { name: 'Accept' }).count()
    await claim.getByRole('button', { name: hasValue ? 'Accept' : 'Skip' }).click()
  }
  await page.getByRole('button', { name: 'Confirm' }).click()
  await expect(page.getByText(TITLE).first()).toBeVisible()

  await page.getByRole('button', { name: 'Log out' }).click()
  await expect(page.getByRole('banner').getByRole('button', { name: 'Log in' })).toBeVisible()
  await expectEmptySellTab(page)
})

test('a photo still being analyzed at log out does not come back', async ({ page }) => {
  let release = () => {}
  const held = new Promise<void>((resolve) => (release = resolve))
  await page.route('**/api/drafts', async (route) => {
    await held
    await route.continue()
  })
  await page.goto('/')
  await register(page, 'Hasty Seller')
  await tab(page, 'Sell').click()
  await page.getByLabel('Choose a photo').setInputFiles({ name: 'photo.png', mimeType: 'image/png', buffer: testPhoto() })
  await page.getByRole('button', { name: 'Analyze photo' }).click()
  await expect(page.getByRole('button', { name: 'Analyzing photo…' })).toBeVisible()

  await page.getByRole('button', { name: 'Log out' }).click()
  await expect(page.getByRole('banner').getByRole('button', { name: 'Log in' })).toBeVisible()
  const answered = page.waitForResponse('**/api/drafts')
  release()
  await (await answered).finished()
  await expectEmptySellTab(page)
  await expect(heading(page, 'Review the details')).toHaveCount(0)
})

test('the header fits a narrow phone', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 700 })
  await page.goto('/')
  const header = page.getByRole('banner')
  await expect(header.getByRole('button', { name: 'Log in' })).toBeVisible()
  // One line each: every button stays at its single-line height.
  for (const button of await header.getByRole('button').all()) {
    expect((await button.boundingBox())!.height).toBeLessThanOrEqual(48)
  }
  const tops = await header.getByRole('navigation').getByRole('button').evaluateAll((all) => all.map((b) => b.getBoundingClientRect().top))
  expect(new Set(tops).size).toBe(1)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375)
})
