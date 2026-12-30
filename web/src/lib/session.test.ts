import { describe, expect, it } from 'vitest'
import type { Listing } from '../api/types'
import { hasDraftForPhoto, initialSession, sessionReducer, type Session, type SessionAction } from './session'

const photo = new File(['a'], 'a.png', { type: 'image/png' })
const otherPhoto = new File(['b'], 'b.png', { type: 'image/png' })
const listing = { id: 'L1', claims: [] } as unknown as Listing
const result = { id: 'L1', status: 'confirmed' as const, title: 'T', description: 'D' }

function run(...actions: SessionAction[]): Session {
  return actions.reduce(sessionReducer, initialSession)
}

const reviewing: SessionAction[] = [
  { type: 'photoChosen', file: photo },
  { type: 'drafted', listing, file: photo, now: 1000 },
  { type: 'decided', id: 'c1', decision: { action: 'edit', value: 'x' } },
  { type: 'typed', id: 'c1', text: 'Galaxy' },
]
const confirmed: SessionAction[] = [...reviewing, { type: 'confirmed', result }]

describe('going back from review', () => {
  const back = run(...reviewing, { type: 'goTo', view: 'upload' })

  it('keeps the photo, draft, choices and start time', () => {
    expect(back).toMatchObject({ view: 'upload', file: photo, draft: { listing, startedAt: 1000 } })
    expect(back.decisions.c1).toEqual({ action: 'edit', value: 'Galaxy' })
    expect(hasDraftForPhoto(back)).toBe(true)
    expect(sessionReducer(back, { type: 'goTo', view: 'review' }).view).toBe('review')
  })

  it('needs a new draft after the photo changes, and then clears the choices', () => {
    const changed = sessionReducer(back, { type: 'photoChosen', file: otherPhoto })
    expect(hasDraftForPhoto(changed)).toBe(false)
    expect(sessionReducer(changed, { type: 'goTo', view: 'review' }).view).toBe('upload')

    const redrafted = sessionReducer(changed, { type: 'drafted', listing, file: otherPhoto, now: 5000 })
    expect(redrafted).toMatchObject({ decisions: {}, texts: {}, draft: { startedAt: 5000 } })
  })
})

describe('after confirming', () => {
  it('can look at the review without changing it', () => {
    const viewing = run(...confirmed, { type: 'goTo', view: 'review' })
    expect(viewing).toMatchObject({ view: 'review', result })

    const after = [
      { type: 'decided', id: 'c1', decision: { action: 'skip', value: '' } },
      { type: 'typed', id: 'c1', text: 'other' },
    ] satisfies SessionAction[]
    expect(after.reduce(sessionReducer, viewing)).toEqual(viewing)
    expect(sessionReducer(viewing, { type: 'goTo', view: 'copy' }).view).toBe('copy')
  })

  it('starts over when going to the first step', () => {
    expect(run(...confirmed, { type: 'goTo', view: 'upload' })).toEqual(initialSession)
  })
})

describe('navigation limits', () => {
  it('ignores going back while busy', () => {
    const busy = run(...reviewing, { type: 'busy', busy: true })
    expect(sessionReducer(busy, { type: 'goTo', view: 'upload' })).toBe(busy)
  })

  it('cannot open the copy page before confirming', () => {
    expect(run(...reviewing, { type: 'goTo', view: 'copy' }).view).toBe('review')
  })
})
