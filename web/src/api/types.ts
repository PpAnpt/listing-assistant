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

export interface Claim {
  id: string
  field: ClaimField
  value: string | null
  source: ClaimSource
  evidence: string | null
  finalValue: string | null
  reviewStatus: ReviewStatus
}

export interface Listing {
  id: string
  status: ListingStatus
  category: Category
  aiMode: AiMode
  title: string
  description: string
  claims: Claim[]
}

export type ConfirmAction = 'accept' | 'edit' | 'reject' | 'skip' | 'provide'

export interface ConfirmRequest {
  secondsSpent: number
  claims: { id: string; action: ConfirmAction; value?: string }[]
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
  | 'internal'
  | 'ai_bad_output'
  | 'ai_unavailable'
  | 'ai_timeout'

export interface ErrorResponse {
  error: { code: ErrorCode; message: string }
}
