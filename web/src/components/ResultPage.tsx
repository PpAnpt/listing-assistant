import { useEffect, useState } from 'react'
import { getListing } from '../api/client'
import type { ConfirmResponse, Listing } from '../api/types'
import { CopyCard } from './CopyCard'
import { SellPanel } from './SellPanel'

interface Props {
  result: ConfirmResponse
  /** The page is on screen. It stays mounted, hidden, while another tab is open. */
  active: boolean
  userId: string | undefined
  onBack: () => void
  onRestart: () => void
}

export function ResultPage({ result, active, userId, onBack, onRestart }: Props) {
  // Fetched separately from the confirm response: isOwner/priceBaht/marketStatus are only on
  // the full Listing, not on the minimal {id, status, title, description} confirm reply.
  const [listing, setListing] = useState<Listing | null>(null)

  // Read again on coming back or changing account: Profile can change the same listing.
  useEffect(() => {
    if (!active) return
    let cancelled = false
    getListing(result.id)
      .then((l) => {
        if (!cancelled) setListing(l)
      })
      .catch(() => {
        // Not being able to show the sell panel isn't worth blocking the copy step over.
        if (!cancelled) setListing(null)
      })
    return () => {
      cancelled = true
    }
  }, [result.id, active, userId])

  return (
    <section className="upload result">
      <button type="button" className="button secondary back" onClick={onBack}>
        Back
      </button>
      <h1>Your listing is ready</h1>
      <CopyCard name="Title" text={result.title} />
      <CopyCard name="Description" text={result.description} />
      {/* The key resets the price box when the saved price changed elsewhere. */}
      {listing?.isOwner && <SellPanel key={listing.priceBaht} listing={listing} onUpdate={setListing} />}
      <button type="button" className="button primary" onClick={onRestart}>
        List another item
      </button>
    </section>
  )
}
