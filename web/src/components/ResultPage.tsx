import { useEffect, useState } from 'react'
import { getListing } from '../api/client'
import type { ConfirmResponse, Listing } from '../api/types'
import { CopyCard } from './CopyCard'
import { SellPanel } from './SellPanel'

interface Props {
  result: ConfirmResponse
  onBack: () => void
  onRestart: () => void
}

export function ResultPage({ result, onBack, onRestart }: Props) {
  // Fetched separately from the confirm response: isOwner/priceBaht/marketStatus are only on
  // the full Listing, not on the minimal {id, status, title, description} confirm reply.
  const [listing, setListing] = useState<Listing | null>(null)

  useEffect(() => {
    let cancelled = false
    getListing(result.id)
      .then((l) => {
        if (!cancelled) setListing(l)
      })
      .catch(() => {
        // Not being able to show the sell panel isn't worth blocking the copy step over.
      })
    return () => {
      cancelled = true
    }
  }, [result.id])

  return (
    <section className="upload result">
      <button type="button" className="button secondary back" onClick={onBack}>
        Back
      </button>
      <h1>Your listing is ready</h1>
      <CopyCard name="Title" text={result.title} />
      <CopyCard name="Description" text={result.description} />
      {listing?.isOwner && <SellPanel listing={listing} onUpdate={setListing} />}
      <button type="button" className="button primary" onClick={onRestart}>
        List another item
      </button>
    </section>
  )
}
