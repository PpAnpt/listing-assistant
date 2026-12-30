import { useRef, useState, type Dispatch, type FormEvent } from 'react'
import { ApiError, confirmListing } from '../api/client'
import { buildConfirmRequest, confirmBlocker, countChecked } from '../lib/review'
import type { Draft, Session, SessionAction } from '../lib/session'
import { ClaimCard } from './ClaimCard'
import { PhotoPreview } from './PhotoPreview'

interface Props {
  session: Session
  draft: Draft
  dispatch: Dispatch<SessionAction>
}

export function ReviewPage({ session, draft, dispatch }: Props) {
  const { listing, file, startedAt } = draft
  const { decisions, texts, busy } = session
  const confirmed = session.result !== null
  // State updates too late to stop a second submit in the same tick; a ref does not.
  const inFlight = useRef(false)
  const [error, setError] = useState<string | null>(null)

  const checked = countChecked(listing.claims, decisions)
  const blocker = confirmBlocker(listing.claims, decisions)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    if (confirmed || blocker || inFlight.current) return
    inFlight.current = true
    dispatch({ type: 'busy', busy: true })
    setError(null)
    try {
      const secondsSpent = Math.round((Date.now() - startedAt) / 1000)
      const body = buildConfirmRequest(listing.claims, decisions, secondsSpent)
      dispatch({ type: 'confirmed', result: await confirmListing(listing.id, body) })
    } catch (caught) {
      // The choices stay as they are so the user can try again.
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      inFlight.current = false
      dispatch({ type: 'busy', busy: false })
    }
  }

  return (
    <div className="review">
      <PhotoPreview file={file} className="review-photo" />
      {/* Enter in a text box must not confirm the listing, so only the button submits. */}
      <form
        onSubmit={handleSubmit}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && event.target instanceof HTMLInputElement) event.preventDefault()
        }}
      >
        {!confirmed && (
          <button
            type="button"
            className="button secondary back"
            disabled={busy}
            onClick={() => dispatch({ type: 'goTo', view: 'upload' })}
          >
            Back
          </button>
        )}
        <h1>Review the details</h1>
        {confirmed && <p className="notice">This listing is already confirmed.</p>}
        {listing.aiMode === 'mock' && (
          <p className="muted">Mock mode: these are sample results, not from your photo.</p>
        )}
        <p role="status" className="progress">
          {checked} of {listing.claims.length} checked
        </p>
        <fieldset disabled={busy || confirmed} className={confirmed ? 'readonly' : undefined}>
          <ul className="claims">
            {listing.claims.map((claim) => (
              <ClaimCard
                key={claim.id}
                claim={claim}
                decision={decisions[claim.id]}
                text={texts[claim.id] ?? claim.value ?? ''}
                onDecide={(decision) => dispatch({ type: 'decided', id: claim.id, decision })}
                onType={(text) => dispatch({ type: 'typed', id: claim.id, text })}
              />
            ))}
          </ul>
        </fieldset>
        <div className="confirm">
          {confirmed ? (
            <button
              type="button"
              className="button primary"
              onClick={() => dispatch({ type: 'goTo', view: 'copy' })}
            >
              Back to copy
            </button>
          ) : (
            <>
              {error && <p role="alert">{error}</p>}
              {blocker && <p className="muted hint">{blocker}</p>}
              <button type="submit" className="button primary" disabled={blocker !== null || busy}>
                {busy ? 'Confirming…' : 'Confirm'}
              </button>
            </>
          )}
        </div>
      </form>
    </div>
  )
}
