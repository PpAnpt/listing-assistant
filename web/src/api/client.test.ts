import { afterEach, describe, expect, it, vi } from 'vitest'
import { confirmListing, createDraft, login, logout, me, register } from './client'

const image = new File(['x'], 'photo.png', { type: 'image/png' })

function respond(body: string, status: number) {
  const fetchMock = vi.fn().mockResolvedValue(new Response(body, { status }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => vi.unstubAllGlobals())

describe('createDraft', () => {
  it('sends the image as FormData without setting headers', async () => {
    const fetchMock = respond('{"id":"abc","claims":[]}', 201)

    await expect(createDraft(image)).resolves.toMatchObject({ id: 'abc' })

    const [path, init] = fetchMock.mock.calls[0]
    expect(path).toBe('/api/drafts')
    expect(init.method).toBe('POST')
    expect(init.headers).toBeUndefined()
    expect((init.body as FormData).get('image')).toBeInstanceOf(File)
  })

  it('shows a readable message for an API error code', async () => {
    respond('{"error":{"code":"ai_timeout","message":"AI service timed out"}}', 504)
    await expect(createDraft(image)).rejects.toThrow('The AI took too long')
  })

  it.each([
    ['', 500],
    ['<html>Bad Gateway</html>', 502],
    ['<html>ok</html>', 200],
  ])('handles a non-JSON response %j with status %i', async (body, status) => {
    respond(body, status)
    await expect(createDraft(image)).rejects.toThrow(`HTTP ${status}`)
  })

  it('handles an unreachable server', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    await expect(createDraft(image)).rejects.toThrow('Cannot reach the server')
  })

  it('handles a timeout', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new DOMException('', 'TimeoutError')))
    await expect(createDraft(image)).rejects.toThrow('took too long')
  })
})

describe('confirmListing', () => {
  it('sends the request as JSON with PUT', async () => {
    const fetchMock = respond('{"id":"abc","status":"confirmed","title":"T","description":""}', 200)
    const body = { secondsSpent: 5, claims: [{ id: '1', action: 'accept' as const, value: '' }] }

    await expect(confirmListing('abc', body)).resolves.toMatchObject({ title: 'T' })

    const [path, init] = fetchMock.mock.calls[0]
    expect(path).toBe('/api/listings/abc')
    expect(init.method).toBe('PUT')
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' })
    expect(JSON.parse(init.body as string)).toEqual(body)
  })

  it('fetches the stored listing when the confirm was already applied', async () => {
    const calls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (path: string, init?: RequestInit) => {
        calls.push(`${init?.method ?? 'GET'} ${path}`)
        if (init?.method === 'PUT') {
          return new Response(
            '{"error":{"code":"already_confirmed","message":"already confirmed"}}',
            { status: 409 },
          )
        }
        return new Response(
          '{"id":"abc","status":"confirmed","category":"other","aiMode":"mock","title":"Stored title","description":"Stored description","claims":[]}',
          { status: 200 },
        )
      }),
    )
    const body = { secondsSpent: 5, claims: [{ id: '1', action: 'accept' as const, value: '' }] }

    await expect(confirmListing('abc', body)).resolves.toEqual({
      id: 'abc',
      status: 'confirmed',
      title: 'Stored title',
      description: 'Stored description',
    })
    expect(calls).toEqual(['PUT /api/listings/abc', 'GET /api/listings/abc'])
  })
})

describe('register', () => {
  it('sends the form as JSON', async () => {
    const fetchMock = respond('{"id":"u1","email":"a@b.com","displayName":"A","role":"user"}', 201)
    const body = { email: 'a@b.com', password: 'goodpassword', displayName: 'A' }

    await expect(register(body)).resolves.toMatchObject({ id: 'u1' })

    const [path, init] = fetchMock.mock.calls[0]
    expect(path).toBe('/api/auth/register')
    expect(init.method).toBe('POST')
    expect(JSON.parse(init.body as string)).toEqual(body)
  })

  it('shows a readable message for a taken email', async () => {
    respond('{"error":{"code":"email_taken","message":"taken"}}', 422)
    await expect(register({ email: 'a@b.com', password: 'goodpassword', displayName: 'A' })).rejects.toThrow(
      'already exists',
    )
  })
})

describe('login', () => {
  it('sends the form as JSON with POST', async () => {
    const fetchMock = respond('{"id":"u1","email":"a@b.com","displayName":"A","role":"user"}', 200)
    await login({ email: 'a@b.com', password: 'goodpassword' })

    const [path, init] = fetchMock.mock.calls[0]
    expect(path).toBe('/api/auth/login')
    expect(init.method).toBe('POST')
  })

  it('shows a readable message for wrong credentials', async () => {
    respond('{"error":{"code":"invalid_credentials","message":"nope"}}', 401)
    await expect(login({ email: 'a@b.com', password: 'wrong' })).rejects.toThrow('Incorrect email or password')
  })
})

describe('logout', () => {
  it('posts with no body', async () => {
    const fetchMock = respond('{}', 200)
    await logout()

    const [path, init] = fetchMock.mock.calls[0]
    expect(path).toBe('/api/auth/logout')
    expect(init.method).toBe('POST')
  })
})

describe('me', () => {
  it('returns the user when logged in', async () => {
    respond('{"id":"u1","email":"a@b.com","displayName":"A","role":"user"}', 200)
    await expect(me()).resolves.toMatchObject({ id: 'u1' })
  })

  it('returns null when not logged in, instead of throwing', async () => {
    respond('{"error":{"code":"unauthorized","message":"not logged in"}}', 401)
    await expect(me()).resolves.toBeNull()
  })

  it('still throws for other errors', async () => {
    respond('{"error":{"code":"internal","message":"boom"}}', 500)
    await expect(me()).rejects.toThrow()
  })
})
