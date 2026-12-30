// Review rules from docs/api.md "confirm a listing". No React here so it can be unit tested.
import type { Claim, ClaimField, ConfirmAction, ConfirmRequest } from '../api/types'

export const MAX_VALUE_LENGTH = 200

/** What the user chose for one claim. `value` is only used by edit and provide. */
export interface Decision {
  action: ConfirmAction
  value: string
}

/** Keyed by claim id. A missing key means the user has not chosen yet. */
export type Decisions = Record<string, Decision | undefined>

export const FIELD_LABELS: Record<ClaimField, string> = {
  item_type: 'Item type',
  brand: 'Brand',
  model: 'Model',
  color: 'Color',
  material: 'Material',
  defect: 'Defect',
  accessory: 'Included accessory',
  size: 'Size',
  storage_capacity: 'Storage capacity',
  battery_health: 'Battery health',
  working_condition: 'Working condition',
  authenticity: 'Authenticity',
  age: 'Age',
  repair_history: 'Repair history',
  completeness: 'Completeness',
}

export function actionsFor(claim: Claim): ConfirmAction[] {
  return claim.value === null ? ['provide', 'skip'] : ['accept', 'edit', 'reject', 'skip']
}

export function needsValue(action: ConfirmAction): boolean {
  return action === 'edit' || action === 'provide'
}

export function valueError(value: string): string | null {
  // Count code points, like the backend counts runes.
  const length = [...value.trim()].length
  if (length === 0) return 'Enter a value.'
  if (length > MAX_VALUE_LENGTH) return `Use ${MAX_VALUE_LENGTH} characters or fewer.`
  return null
}

export function isChecked(decision: Decision | undefined): boolean {
  if (!decision) return false
  return !needsValue(decision.action) || valueError(decision.value) === null
}

export function countChecked(claims: Claim[], decisions: Decisions): number {
  return claims.filter((claim) => isChecked(decisions[claim.id])).length
}

/** Why the listing cannot be confirmed yet, or null if it can. */
export function confirmBlocker(claims: Claim[], decisions: Decisions): string | null {
  const itemType = claims.find((claim) => claim.field === 'item_type')
  if (!itemType) return 'This draft has no item type, so it cannot be confirmed.'

  const action = decisions[itemType.id]?.action
  if (action === 'reject' || action === 'skip') {
    return `A listing needs an item type. ${itemType.value === null ? 'Add one' : 'Accept or edit it'} to confirm.`
  }

  const left = claims.length - countChecked(claims, decisions)
  if (left > 0) return `Check every item to confirm (${left} left).`
  return null
}

export function buildConfirmRequest(
  claims: Claim[],
  decisions: Decisions,
  secondsSpent: number,
): ConfirmRequest {
  return {
    secondsSpent,
    claims: claims.map((claim) => {
      const decision = decisions[claim.id]
      if (!decision || !isChecked(decision)) {
        throw new Error(`Claim ${claim.id} has not been checked`)
      }
      const value = needsValue(decision.action) ? decision.value.trim() : ''
      return { id: claim.id, action: decision.action, value }
    }),
  }
}
