// Takes the README screenshots from a running web app whose API uses Gemini. Sends the photo once.
//   npm run screenshots -- <path to a photo>
import { chromium, type Locator } from '@playwright/test'
import { join, resolve } from 'node:path'

const photo = process.argv[2]
if (!photo) throw new Error('Usage: npm run screenshots -- <path to a photo>')

const url = process.env.SCREENSHOT_URL || 'http://localhost:5173'
const mode = process.env.SCREENSHOT_AI_MODE || 'gemini'
const out = resolve(process.env.SCREENSHOT_DIR || join(import.meta.dirname, '..', '..', 'docs', 'images'))

const health = await (await fetch(`${url}/healthz`)).json()
if (health.aiMode !== mode) throw new Error(`The API is in ${health.aiMode} mode, expected ${mode}`)

const browser = await chromium.launch({ channel: process.env.E2E_CHANNEL || 'msedge' })
try {
  // Reduced motion turns the transitions off, so no screenshot catches one halfway.
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 }, reducedMotion: 'reduce' })
  await page.goto(url)
  await page.getByLabel('Choose a photo').setInputFiles(resolve(photo))
  await page.getByRole('img').waitFor()
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ path: join(out, '1-upload.png') })

  await page.getByRole('button', { name: 'Analyze photo' }).click()
  const review = page.getByRole('heading', { name: 'Review the details' })
  const failure = page.getByRole('alert')
  await review.or(failure).waitFor({ timeout: 90_000 })
  if (await failure.isVisible()) throw new Error(`Upload failed, not retrying: ${await failure.innerText()}`)

  // Values typed by the seller, as written on the note in the photo.
  const seller: Record<string, string> = { 'Storage capacity': '128 GB', 'Battery health': '89%' }
  const press = (card: Locator, name: string) => card.getByRole('button', { name, exact: true }).click()
  for (const card of await page.locator('.claim').all()) {
    const label = await card.getByRole('heading').innerText()
    const source = await card.locator('.badge').innerText()
    console.log(`${label} [${source}]: ${await card.locator('.claim-value').innerText()}`)
    if (await card.getByRole('button', { name: 'Accept' }).count()) {
      await press(card, 'Accept')
    } else if (seller[label]) {
      await press(card, 'Add value')
      await card.getByRole('textbox').fill(seller[label])
    } else {
      await press(card, 'Skip')
    }
  }
  // Scroll so the typed values show next to the photo, which stays in view.
  await page.evaluate(() => (document.activeElement as HTMLElement).blur())
  const condition = page.locator('.claim').filter({ hasText: 'Working condition' })
  await condition.evaluate((element) => element.scrollIntoView())
  await page.screenshot({ path: join(out, '2-review.png') })

  await page.getByRole('button', { name: 'Confirm' }).click()
  await page.getByRole('heading', { name: 'Your listing is ready' }).waitFor()
  await page.screenshot({ path: join(out, '3-copy.png'), fullPage: true })
  console.log(`Saved 3 screenshots to ${out}`)
} finally {
  await browser.close()
}
