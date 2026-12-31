import { useEffect, useState } from 'react'
import { ApiError, myListings } from '../api/client'
import type { Listing } from '../api/types'
import { SellPanel } from './SellPanel'

interface Props {
  onClose: () => void
}

type State =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; listings: Listing[] }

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
    <div className="upload">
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
        <ul className="my-listings">
          {state.listings.map((l) => (
            <li key={l.id}>
              <h2>{l.title || '(untitled)'}</h2>
              <SellPanel listing={l} onUpdate={updateListing} />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
