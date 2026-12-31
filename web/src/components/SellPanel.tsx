import { useId, useState, type FormEvent } from 'react'
import { ApiError, hideListing, listingPhotoUrl, publishListing, setListingPrice, showListing } from '../api/client'
import type { Listing } from '../api/types'
import { formatBaht } from '../lib/format'

interface Props {
  listing: Listing
  onUpdate: (listing: Listing) => void
  /** Only the controls, for a listing card that already shows the photo, price and status. */
  compact?: boolean
}

/** The price-and-publish controls for a listing the current user owns. Used both right after
 * confirming a listing and, in compact form, on the Profile page. */
export function SellPanel({ listing, onUpdate, compact = false }: Props) {
  const [price, setPrice] = useState(listing.priceBaht !== null ? String(listing.priceBaht) : '')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  // The same listing can be on the hidden Sell tab and on Profile at once.
  const priceId = useId()

  async function run(action: () => Promise<Listing>) {
    setBusy(true)
    setError(null)
    try {
      onUpdate(await action())
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      setBusy(false)
    }
  }

  function handlePriceSubmit(event: FormEvent) {
    event.preventDefault()
    const priceBaht = Math.trunc(Number(price))
    if (listing.marketStatus === 'unpublished') {
      void run(() => publishListing(listing.id, priceBaht))
    } else {
      void run(() => setListingPrice(listing.id, priceBaht))
    }
  }

  if (compact) {
    const hidden = listing.marketStatus === 'hidden'
    return (
      <div className="my-card-controls">
        <form className="my-card-price" onSubmit={handlePriceSubmit}>
          <label htmlFor={priceId} className="visually-hidden">
            Price (THB)
          </label>
          <input
            id={priceId}
            type="number"
            inputMode="numeric"
            placeholder="THB"
            min={1}
            max={10_000_000}
            step={1}
            value={price}
            onChange={(event) => setPrice(event.target.value)}
            disabled={busy}
            required
          />
          <button type="submit" className="button secondary" disabled={busy}>
            {listing.marketStatus === 'unpublished' ? 'Publish' : 'Save'}
          </button>
        </form>
        {error && <p role="alert">{error}</p>}
        {listing.marketStatus !== 'unpublished' && (
          <button
            type="button"
            className="button secondary"
            disabled={busy}
            onClick={() => void run(() => (hidden ? showListing(listing.id) : hideListing(listing.id)))}
          >
            {hidden ? 'Show on marketplace' : 'Hide from marketplace'}
          </button>
        )}
      </div>
    )
  }

  return (
    <div className="card sell-panel">
      <h2>Sell this item</h2>
      {listing.hasPhoto && <img src={listingPhotoUrl(listing.id)} alt="" className="sell-photo" />}
      <form className="field" onSubmit={handlePriceSubmit}>
        <label htmlFor={priceId}>Price (THB)</label>
        <input
          id={priceId}
          type="number"
          inputMode="numeric"
          min={1}
          max={10_000_000}
          step={1}
          value={price}
          onChange={(event) => setPrice(event.target.value)}
          disabled={busy}
          required
        />
        {error && <p role="alert">{error}</p>}
        <button type="submit" className="button primary" disabled={busy}>
          {listing.marketStatus === 'unpublished' ? 'Publish' : 'Save price'}
        </button>
      </form>
      {listing.marketStatus === 'published' && (
        <>
          <p className="muted hint">Listed at {formatBaht(listing.priceBaht ?? 0)}</p>
          <button
            type="button"
            className="button secondary"
            disabled={busy}
            onClick={() => void run(() => hideListing(listing.id))}
          >
            Hide from the marketplace
          </button>
        </>
      )}
      {listing.marketStatus === 'hidden' && (
        <>
          <p className="muted hint">Hidden from buyers</p>
          <button
            type="button"
            className="button secondary"
            disabled={busy}
            onClick={() => void run(() => showListing(listing.id))}
          >
            Show on the marketplace
          </button>
        </>
      )}
    </div>
  )
}
