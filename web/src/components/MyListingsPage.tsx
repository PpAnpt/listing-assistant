import { useEffect, useState } from 'react'
import { ApiError, listingPhotoUrl, myListings } from '../api/client'
import type { Listing, MarketStatus } from '../api/types'
import { formatBaht } from '../lib/format'
import { SellPanel } from './SellPanel'

interface Props {
  onClose: () => void
}

type State =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; listings: Listing[] }

const STATUS_BADGES: Record<MarketStatus, { label: string; className: string }> = {
  published: { label: 'Published', className: 'badge visible' },
  hidden: { label: 'Hidden', className: 'badge inferred' },
  unpublished: { label: 'Not published', className: 'badge unknown' },
}

export function MyListingsPage({ onClose }: Props) {
  const [state, setState] = useState<State>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
    myListings()
      .then((listings) => {
        if (!cancelled) setState({ status: 'ready', listings })
      })
      .catch((caught) => {
        if (!cancelled) {
          setState({
            status: 'error',
            message: caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.',
          })
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  function updateListing(updated: Listing) {
    setState((s) => (s.status === 'ready' ? { ...s, listings: s.listings.map((l) => (l.id === updated.id ? updated : l)) } : s))
  }

  return (
    <div className="upload my-page">
      <button type="button" className="button secondary back" onClick={onClose}>
        Back
      </button>
      <h1>My listings</h1>
      {state.status === 'loading' && <p className="muted">Loading…</p>}
      {state.status === 'error' && <p role="alert">{state.message}</p>}
      {state.status === 'ready' && state.listings.length === 0 && (
        <p className="muted">You haven't confirmed any listings yet.</p>
      )}
      {state.status === 'ready' && (
        <ul className="market-grid my-grid">
          {state.listings.map((l) => (
            <li key={l.id} className="market-card my-card">
              {l.hasPhoto ? (
                <img src={listingPhotoUrl(l.id)} alt="" loading="lazy" />
              ) : (
                <div className="market-card-no-photo" aria-hidden="true" />
              )}
              <h2 className="market-card-title my-card-title" title={l.title}>
                {l.title || '(untitled)'}
              </h2>
              <p className={l.priceBaht !== null ? 'market-price' : 'muted'}>
                {l.priceBaht !== null ? formatBaht(l.priceBaht) : 'No price yet'}
              </p>
              <span className={STATUS_BADGES[l.marketStatus].className}>{STATUS_BADGES[l.marketStatus].label}</span>
              <SellPanel listing={l} onUpdate={updateListing} compact />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
