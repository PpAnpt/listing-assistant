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
  await page.getByRole('button', { name: 'Sell', exact: true }).click()
  await page.getByLabel('Choose a photo').setInputFiles(resolve(photo))
  await page.getByRole('img').waitFor()
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ path: join(out, '1-upload.png') })

  await page.getByRole('button', { name: 'Analyze photo' }).click()
  const review = page.getByRole('heading', { name: 'Review the details' })
  const failure = page.getByRole('alert')
  await review.or(failure).waitFor({ timeout: 90_000 })
  if (await failure.isVisible()) throw new Error(`Upload failed, not retrying: ${await failure.innerText()}`)

  const press = (card: Locator, name: string) => card.getByRole('button', { name, exact: true }).click()
  const cards = await page.locator('.claim').all()
  for (const card of cards) {
    const label = await card.getByRole('heading').innerText()
    const source = await card.locator('.badge').innerText()
    console.log(`${label} [${source}]: ${await card.locator('.claim-value').innerText()}`)
  }

  // Review shot: from the top, some claims accepted and others still open, down to the first unknown one.
  for (const name of ['Brand', 'Model', 'Color']) {
    const card = page.locator('.claim').filter({ has: page.getByRole('heading', { name, exact: true }) })
    if (await card.getByRole('button', { name: 'Accept' }).count()) await press(card, 'Accept')
  }
  await page.mouse.move(2, 600)
  await page.setViewportSize({ width: 1280, height: 2000 })
  await page.evaluate(() => {
    ;(document.activeElement as HTMLElement).blur()
    window.scrollTo(0, 0)
  })
  const unknown = page.locator('.claim').filter({ has: page.locator('.badge.unknown') }).first()
  const box = await unknown.boundingBox()
  if (!box) throw new Error('No unknown claim to show')
  // The image ends in the gap under that card, so no card is cut.
  await page.setViewportSize({ width: 1280, height: Math.round(box.y + box.height) + 6 })
  await page.screenshot({ path: join(out, '2-review.png') })
  await page.setViewportSize({ width: 1280, height: 900 })

  // Finish the review. The values typed here are the ones on the note in the README's photo.
  const seller: Record<string, string> = { 'Storage capacity': '128 GB', 'Battery health': '89%' }
  for (const card of cards) {
    const label = await card.getByRole('heading').innerText()
    if (await card.getByRole('button', { name: 'Accept' }).count()) {
      await press(card, 'Accept')
    } else if (seller[label]) {
      await press(card, 'Add value')
      await card.getByRole('textbox').fill(seller[label])
    } else {
      await press(card, 'Skip')
    }
  }

  await page.getByRole('button', { name: 'Confirm' }).click()
  await page.getByRole('heading', { name: 'Your listing is ready' }).waitFor()
  await page.screenshot({ path: join(out, '3-copy.png'), fullPage: true })
  console.log(`Saved 3 screenshots to ${out}`)
} finally {
  await browser.close()
}
