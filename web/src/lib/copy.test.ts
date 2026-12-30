import { afterEach, describe, expect, it, vi } from 'vitest'
import { copyText } from './copy'

afterEach(() => vi.unstubAllGlobals())

describe('copyText', () => {
  it('writes the text with its line breaks', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })

    await expect(copyText('Brand: A\nColor: B')).resolves.toBe(true)
    expect(writeText).toHaveBeenCalledWith('Brand: A\nColor: B')
  })

  it('reports a refused write', async () => {
    vi.stubGlobal('navigator', { clipboard: { writeText: vi.fn().mockRejectedValue(new Error('denied')) } })
    await expect(copyText('x')).resolves.toBe(false)
  })

  it('reports a browser without a clipboard', async () => {
    vi.stubGlobal('navigator', {})
    await expect(copyText('x')).resolves.toBe(false)
  })
})
