// The only module that calls fetch.
import type { ConfirmRequest, ConfirmResponse, ErrorCode, ErrorResponse, Listing } from './types'

// The backend may try the AI twice at 30 s each, so wait a bit longer than that.
const TIMEOUT_MS = 70_000

const ERROR_MESSAGES: Record<ErrorCode, string> = {
  invalid_file: 'This file could not be read. Choose a JPEG, PNG, or WebP image.',
  invalid_request: 'The server rejected the request.',
  not_found: 'This listing was not found.',
  already_confirmed: 'This listing is already confirmed.',
  file_too_large: 'The image is larger than 5 MB.',
  invalid_action: 'One of the review actions is not allowed.',
  invalid_value: 'One of the values is not valid.',
  unresolved_claims: 'Not all items have been reviewed yet.',
  missing_required: 'A required item is missing.',
  internal: 'Something went wrong on the server. Please try again.',
  ai_bad_output: 'The AI returned a result we could not use. Please try again.',
  ai_unavailable: 'The AI service is unavailable. Please try again later.',
  ai_timeout: 'The AI took too long to respond. Please try again.',
}

/** An error whose message is safe to show to the user. */
export class ApiError extends Error {
  code: ErrorCode | undefined

  constructor(message: string, code?: ErrorCode) {
    super(message)
    this.code = code
  }
}

export async function createDraft(image: File): Promise<Listing> {
  const form = new FormData()
  form.append('image', image)
  // No Content-Type header: the browser adds it with the multipart boundary.
  return request<Listing>('/api/drafts', { method: 'POST', body: form })
}

export async function confirmListing(id: string, body: ConfirmRequest): Promise<ConfirmResponse> {
  try {
    return await request<ConfirmResponse>(`/api/listings/${encodeURIComponent(id)}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
  } catch (error) {
    // The confirm may have already gone through on a previous attempt whose response was lost.
    // Fetch the stored listing instead of leaving the seller with nothing to copy.
    if (error instanceof ApiError && error.code === 'already_confirmed') {
      const listing = await request<Listing>(`/api/listings/${encodeURIComponent(id)}`, { method: 'GET' })
      return { id: listing.id, status: listing.status, title: listing.title, description: listing.description }
    }
    throw error
  }
}

async function request<T>(path: string, init: RequestInit): Promise<T> {
  let response: Response
  let body: unknown
  try {
    response = await fetch(path, { ...init, signal: AbortSignal.timeout(TIMEOUT_MS) })
    body = parseJson(await response.text())
  } catch (error) {
    if (error instanceof DOMException && error.name === 'TimeoutError') {
      throw new ApiError('The server took too long to respond. Please try again.')
    }
    throw new ApiError('Cannot reach the server. Check your connection and try again.')
  }

  if (response.ok && isObject(body)) {
    return body as T
  }
  if (isErrorResponse(body)) {
    throw new ApiError(ERROR_MESSAGES[body.error.code] ?? body.error.message, body.error.code)
  }
  // Not our JSON: typically the dev proxy or a gateway answering because the backend is down.
  throw new ApiError(
    `The server is unavailable or sent an unexpected response (HTTP ${response.status}). Please try again.`,
  )
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

function isObject(value: unknown): value is object {
  return typeof value === 'object' && value !== null
}

function isErrorResponse(body: unknown): body is ErrorResponse {
  return isObject(body) && 'error' in body && isObject(body.error) && 'code' in body.error
}
