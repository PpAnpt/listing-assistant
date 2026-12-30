import { useRef, useState, type FormEvent } from 'react'
import { ApiError, confirmListing } from '../api/client'
import type { ConfirmResponse, Listing } from '../api/types'
import { buildConfirmRequest, confirmBlocker, countChecked, type Decisions } from '../lib/review'
import { ClaimCard } from './ClaimCard'
import { PhotoPreview } from './PhotoPreview'

interface Props {
  listing: Listing
  file: File
  onConfirmed: (result: ConfirmResponse) => void
}

export function ReviewPage({ listing, file, onConfirmed }: Props) {
  const [decisions, setDecisions] = useState<Decisions>({})
  const [startedAt] = useState(() => Date.now())
  const [sending, setSending] = useState(false)
  // State updates too late to stop a second submit in the same tick; a ref does not.
  const inFlight = useRef(false)
  const [error, setError] = useState<string | null>(null)

  const checked = countChecked(listing.claims, decisions)
  const blocker = confirmBlocker(listing.claims, decisions)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    if (blocker || inFlight.current) return
    inFlight.current = true
    setSending(true)
    setError(null)
    try {
      const secondsSpent = Math.round((Date.now() - startedAt) / 1000)
      const body = buildConfirmRequest(listing.claims, decisions, secondsSpent)
      onConfirmed(await confirmListing(listing.id, body))
    } catch (caught) {
      // The choices stay as they are so the user can try again.
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      inFlight.current = false
      setSending(false)
    }
  }

  return (
    <div className="review">
      <div className="review-photo card">
        <PhotoPreview file={file} />
      </div>
      {/* Enter in a text box must not confirm the listing, so only the button submits. */}
      <form
        onSubmit={handleSubmit}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && event.target instanceof HTMLInputElement) event.preventDefault()
        }}
      >
        <h1>Review the details</h1>
        {listing.aiMode === 'mock' && (
          <p className="muted">Mock mode: these are sample results, not from your photo.</p>
        )}
        <p role="status" className="progress">
          {checked} of {listing.claims.length} checked
        </p>
        <fieldset disabled={sending}>
          <ul className="claims">
            {listing.claims.map((claim) => (
              <ClaimCard
                key={claim.id}
                claim={claim}
                decision={decisions[claim.id]}
                onDecide={(decision) => setDecisions((current) => ({ ...current, [claim.id]: decision }))}
              />
            ))}
          </ul>
        </fieldset>
        <div className="confirm">
          {error && <p role="alert">{error}</p>}
          {blocker && <p className="muted hint">{blocker}</p>}
          <button type="submit" className="button primary" disabled={blocker !== null || sending}>
            {sending ? 'Confirming…' : 'Confirm'}
          </button>
        </div>
      </form>
    </div>
  )
}
