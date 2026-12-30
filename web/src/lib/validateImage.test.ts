import { describe, expect, it } from 'vitest'
import { MAX_BYTES, validateImage } from './validateImage'

describe('validateImage', () => {
  it.each(['image/jpeg', 'image/png', 'image/webp'])('accepts %s', (type) => {
    expect(validateImage({ type, size: 1000 })).toBeNull()
  })

  it.each(['image/gif', 'image/heic', 'application/pdf', ''])('rejects type "%s"', (type) => {
    expect(validateImage({ type, size: 1000 })).toMatch('JPEG, PNG, or WebP')
  })

  it('accepts exactly 5 MB and rejects one byte more', () => {
    expect(validateImage({ type: 'image/png', size: MAX_BYTES })).toBeNull()
    expect(validateImage({ type: 'image/png', size: MAX_BYTES + 1 })).toMatch('5 MB')
  })
})
