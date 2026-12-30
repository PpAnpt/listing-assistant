import { useState } from 'react'
import type { Claim, ClaimSource, ConfirmAction } from '../api/types'
import { actionsFor, FIELD_LABELS, needsValue, valueError, type Decision } from '../lib/review'

const ACTION_LABELS: Record<ConfirmAction, string> = {
  accept: 'Accept',
  edit: 'Edit',
  reject: 'Reject',
  skip: 'Skip',
  provide: 'Add value',
}

const SOURCE_LABELS: Record<ClaimSource, string> = {
  visible: 'Visible',
  inferred: 'Inferred',
  unknown: 'Unknown',
  user_provided: 'Added by you',
}

interface Props {
  claim: Claim
  decision: Decision | undefined
  /** The text for edit or add value. */
  text: string
  onDecide: (decision: Decision) => void
  onType: (text: string) => void
}

export function ClaimCard({ claim, decision, text, onDecide, onType }: Props) {
  // Focus the text box after a click, but not when coming back to this page.
  const [justOpened, setJustOpened] = useState(false)
  // A value chosen before leaving the page shows its error right away.
  const [touched, setTouched] = useState(decision !== undefined && needsValue(decision.action))

  const label = FIELD_LABELS[claim.field]
  const editing = decision !== undefined && needsValue(decision.action)
  const problem = editing && touched ? valueError(text) : null
  const inputId = `value-${claim.id}`

  return (
    <li className="card claim">
      <div className="claim-head">
        <h3>{label}</h3>
        <span className={`badge ${claim.source}`}>{SOURCE_LABELS[claim.source]}</span>
      </div>
      <p className={claim.value === null ? 'claim-value muted' : 'claim-value'}>
        {claim.value ?? 'Not known from the photo'}
      </p>
      {claim.evidence && <p className="muted hint">Evidence: {claim.evidence}</p>}

      <div className="actions" role="group" aria-label={`Choice for ${label}`}>
        {actionsFor(claim).map((action) => (
          <button
            key={action}
            type="button"
            className="button secondary"
            aria-pressed={decision?.action === action}
            onClick={() => {
              setJustOpened(needsValue(action))
              onDecide({ action, value: needsValue(action) ? text : '' })
            }}
          >
            {ACTION_LABELS[action]}
          </button>
        ))}
      </div>

      {editing && (
        <div className="field">
          <label htmlFor={inputId}>{decision.action === 'edit' ? 'New value' : 'Value'}</label>
          <input
            id={inputId}
            type="text"
            value={text}
            autoFocus={justOpened}
            aria-invalid={problem !== null}
            aria-describedby={problem ? `${inputId}-error` : undefined}
            onBlur={() => setTouched(true)}
            onChange={(event) => {
              setTouched(true)
              onType(event.target.value)
            }}
          />
          {problem && (
            <p id={`${inputId}-error`} role="alert">
              {problem}
            </p>
          )}
        </div>
      )}
    </li>
  )
}
