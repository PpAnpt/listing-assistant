// Mirrors docs/api.md. Change that file first (and tell both team members).

export type ListingStatus = 'reviewing' | 'confirmed'

export type Category = 'phone' | 'camera' | 'computer' | 'clothing' | 'book' | 'other'

export type ClaimField =
  | 'item_type'
  | 'brand'
  | 'model'
  | 'color'
  | 'material'
  | 'defect'
  | 'accessory'
  | 'size'
  | 'storage_capacity'
  | 'battery_health'
  | 'working_condition'
  | 'authenticity'
  | 'age'
  | 'repair_history'
  | 'completeness'

export type ClaimSource = 'visible' | 'inferred' | 'unknown' | 'user_provided'

export type ReviewStatus = 'pending' | 'accepted' | 'edited' | 'rejected' | 'provided' | 'skipped'

export type AiMode = 'mock' | 'gemini'

export type UserRole = 'user' | 'admin'

export interface User {
  id: string
  email: string
  displayName: string
  role: UserRole
}

export interface RegisterRequest {
  email: string
  password: string
  displayName: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface Claim {
  id: string
  field: ClaimField
  value: string | null
  source: ClaimSource
  evidence: string | null
  finalValue: string | null
  reviewStatus: ReviewStatus
}

export type MarketStatus = 'unpublished' | 'published' | 'hidden'

export interface Listing {
  id: string
  status: ListingStatus
  category: Category
  aiMode: AiMode
  title: string
  description: string
  claims: Claim[]
  isOwner: boolean
  hasPhoto: boolean
  priceBaht: number | null
  marketStatus: MarketStatus
}

export interface MyListingsResponse {
  listings: Listing[]
}

export type MarketSort = 'newest' | 'price'

export interface MarketQuery {
  q?: string
  category?: Category
  sort?: MarketSort
  page?: number
}

export interface MarketListResponse {
  listings: Listing[]
  page: number
  pageSize: number
  totalCount: number
}

export type ConfirmAction = 'accept' | 'edit' | 'reject' | 'skip' | 'provide'

export interface ConfirmRequest {
  secondsSpent: number
  claims: { id: string; action: ConfirmAction; value: string }[]
}

export interface ConfirmResponse {
  id: string
  status: ListingStatus
  title: string
  description: string
}

export interface Health {
  status: 'ok' | 'degraded'
  db: 'ok' | 'error'
  aiMode: AiMode
}

export type ErrorCode =
  | 'invalid_file'
  | 'invalid_request'
  | 'not_found'
  | 'already_confirmed'
  | 'file_too_large'
  | 'invalid_action'
  | 'invalid_value'
  | 'unresolved_claims'
  | 'missing_required'
  | 'invalid_email'
  | 'weak_password'
  | 'email_taken'
  | 'invalid_credentials'
  | 'unauthorized'
  | 'invalid_price'
  | 'not_confirmed'
  | 'not_published'
  | 'internal'
  | 'ai_bad_output'
  | 'ai_unavailable'
  | 'ai_timeout'

export interface ErrorResponse {
  error: { code: ErrorCode; message: string }
}
