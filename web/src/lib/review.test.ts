import { describe, expect, it } from 'vitest'
import type { Claim } from '../api/types'
import {
  actionsFor,
  buildConfirmRequest,
  confirmBlocker,
  countChecked,
  valueError,
  type Decisions,
} from './review'

function claim(id: string, field: Claim['field'], value: string | null): Claim {
  const source = value === null ? 'unknown' : 'visible'
  return { id, field, value, source, evidence: null, finalValue: null, reviewStatus: 'pending' }
}

const claims = [
  claim('1', 'item_type', 'Mobile phone'),
  claim('2', 'model', 'Galaxy A54'),
  claim('3', 'storage_capacity', null),
  claim('4', 'age', null),
]

const complete: Decisions = {
  '1': { action: 'accept', value: '' },
  '2': { action: 'edit', value: '  Galaxy A34 ' },
  '3': { action: 'provide', value: '128 GB' },
  '4': { action: 'skip', value: 'left over text' },
}

describe('actionsFor', () => {
  it('depends on whether the claim has a value', () => {
    expect(actionsFor(claims[0])).toEqual(['accept', 'edit', 'reject', 'skip'])
    expect(actionsFor(claims[2])).toEqual(['provide', 'skip'])
  })
})

describe('valueError', () => {
  it('requires 1-200 characters after trimming', () => {
    expect(valueError('   ')).toBe('Enter a value.')
    expect(valueError(' a ')).toBeNull()
    expect(valueError(`  ${'a'.repeat(200)}  `)).toBeNull()
    expect(valueError('a'.repeat(201))).toMatch('200')
  })

  it('counts an emoji as one character', () => {
    expect(valueError('📱'.repeat(200))).toBeNull()
  })
})

describe('countChecked and confirmBlocker', () => {
  it('starts with nothing checked', () => {
    expect(countChecked(claims, {})).toBe(0)
    expect(confirmBlocker(claims, {})).toMatch('4 left')
  })

  it('does not count an edit or a new value that is invalid', () => {
    const decisions: Decisions = { ...complete, '3': { action: 'provide', value: ' ' } }
    expect(countChecked(claims, decisions)).toBe(3)
    expect(confirmBlocker(claims, decisions)).toMatch('1 left')
  })

  it.each(['reject', 'skip'] as const)('needs an item type: %s blocks confirming', (action) => {
    const decisions: Decisions = { ...complete, '1': { action, value: '' } }
    expect(confirmBlocker(claims, decisions)).toMatch('needs an item type')
  })

  it('accepts an item type that the user added', () => {
    const unknownType = [claim('1', 'item_type', null)]
    expect(confirmBlocker(unknownType, { '1': { action: 'provide', value: 'Bag' } })).toBeNull()
  })

  it('allows confirming when everything is checked', () => {
    expect(confirmBlocker(claims, complete)).toBeNull()
  })
})

describe('buildConfirmRequest', () => {
  it('sends every claim once, with trimmed values only for edit and provide', () => {
    expect(buildConfirmRequest(claims, complete, 42)).toEqual({
      secondsSpent: 42,
      claims: [
        { id: '1', action: 'accept', value: '' },
        { id: '2', action: 'edit', value: 'Galaxy A34' },
        { id: '3', action: 'provide', value: '128 GB' },
        { id: '4', action: 'skip', value: '' },
      ],
    })
  })

  it('refuses to build a request with an unchecked claim', () => {
    expect(() => buildConfirmRequest(claims, {}, 1)).toThrow('has not been checked')
  })
})
