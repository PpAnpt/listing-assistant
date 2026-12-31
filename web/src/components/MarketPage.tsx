import { useEffect, useState, type FormEvent } from 'react'
import { ApiError, getListing, listMarket, listingPhotoUrl } from '../api/client'
import type { Category, Listing, MarketListResponse, MarketSort } from '../api/types'

interface Props {
  onClose: () => void
}

const CATEGORY_LABELS: Record<Category, string> = {
  phone: 'Phone',
  camera: 'Camera',
  computer: 'Computer',
  clothing: 'Clothing',
  book: 'Book',
  other: 'Other',
}

function formatBaht(priceBaht: number): string {
  return `${priceBaht.toLocaleString('en-US')} THB`
}

interface Filters {
  q: string
  category: Category | ''
  sort: MarketSort
  page: number
}

const initialFilters: Filters = { q: '', category: '', sort: 'newest', page: 1 }

type ListState =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; data: MarketListResponse }

type DetailState =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; listing: Listing }

export function MarketPage({ onClose }: Props) {
  // The search box's text as the user types it; only copied into `filters.q` on submit, so
  // typing alone doesn't re-run the search.
  const [qInput, setQInput] = useState('')
  const [filters, setFilters] = useState<Filters>(initialFilters)
  const [list, setList] = useState<ListState>({ status: 'loading' })
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [detail, setDetail] = useState<DetailState>({ status: 'loading' })

  // Starts loading from the event that changes `filters`, not from this effect, so the fetch
  // below only ever synchronizes its own result with state.
  useEffect(() => {
    let cancelled = false
    listMarket({ q: filters.q || undefined, category: filters.category || undefined, sort: filters.sort, page: filters.page })
      .then((data) => {
        if (!cancelled) setList({ status: 'ready', data })
      })
      .catch((caught) => {
        if (!cancelled) {
          setList({
            status: 'error',
            message: caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.',
          })
        }
      })
    return () => {
      cancelled = true
    }
  }, [filters])

  useEffect(() => {
    if (!selectedId) return
    let cancelled = false
    getListing(selectedId)
      .then((listing) => {
        if (!cancelled) setDetail({ status: 'ready', listing })
      })
      .catch((caught) => {
        if (!cancelled) {
          setDetail({
            status: 'error',
            message: caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.',
          })
        }
      })
    return () => {
      cancelled = true
    }
  }, [selectedId])

  function applyFilters(next: Partial<Filters>) {
    setList({ status: 'loading' })
    setFilters((current) => ({ ...current, ...next }))
  }

  function openDetail(id: string) {
    setDetail({ status: 'loading' })
    setSelectedId(id)
  }

  function handleSearchSubmit(event: FormEvent) {
    event.preventDefault()
    applyFilters({ q: qInput, page: 1 })
  }

  if (selectedId) {
    return (
      <div className="upload market-detail">
        <button type="button" className="button secondary back" onClick={() => setSelectedId(null)}>
          Back to marketplace
        </button>
        {detail.status === 'loading' && <p className="muted">Loading…</p>}
        {detail.status === 'error' && <p role="alert">{detail.message}</p>}
        {detail.status === 'ready' && (
          <div className="card">
            {detail.listing.hasPhoto && (
              <img src={listingPhotoUrl(detail.listing.id)} alt="" className="market-detail-photo" />
            )}
            <h1>{detail.listing.title || '(untitled)'}</h1>
            {detail.listing.priceBaht !== null && <p className="market-price">{formatBaht(detail.listing.priceBaht)}</p>}
            <p className="copy-text">{detail.listing.description}</p>
          </div>
        )}
      </div>
    )
  }

  return (
    <div className="upload market">
      <button type="button" className="button secondary back" onClick={onClose}>
        Back
      </button>
      <h1>Marketplace</h1>
      <form className="market-filters" onSubmit={handleSearchSubmit}>
        <input
          type="search"
          aria-label="Search"
          placeholder="Search listings…"
          value={qInput}
          maxLength={100}
          onChange={(event) => setQInput(event.target.value)}
        />
        <select
          aria-label="Category"
          value={filters.category}
          onChange={(event) => applyFilters({ category: event.target.value as Category | '', page: 1 })}
        >
          <option value="">All categories</option>
          {Object.entries(CATEGORY_LABELS).map(([value, label]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </select>
        <select
          aria-label="Sort"
          value={filters.sort}
          onChange={(event) => applyFilters({ sort: event.target.value as MarketSort, page: 1 })}
        >
          <option value="newest">Newest</option>
          <option value="price">Price: low to high</option>
        </select>
        <button type="submit" className="button secondary">
          Search
        </button>
      </form>

      {list.status === 'loading' && <p className="muted">Loading…</p>}
      {list.status === 'error' && <p role="alert">{list.message}</p>}
      {list.status === 'ready' && list.data.listings.length === 0 && (
        <p className="muted">No listings match your search.</p>
      )}
      {list.status === 'ready' && list.data.listings.length > 0 && (
        <>
          <ul className="market-grid">
            {list.data.listings.map((item) => (
              <li key={item.id}>
                <button type="button" className="market-card" onClick={() => openDetail(item.id)}>
                  {item.hasPhoto ? (
                    <img src={listingPhotoUrl(item.id)} alt="" />
                  ) : (
                    <div className="market-card-no-photo" aria-hidden="true" />
                  )}
                  <span className="market-card-title">{item.title || '(untitled)'}</span>
                  {item.priceBaht !== null && <span className="market-price">{formatBaht(item.priceBaht)}</span>}
                </button>
              </li>
            ))}
          </ul>
          <div className="market-pagination">
            <button
              type="button"
              className="button secondary"
              disabled={filters.page <= 1}
              onClick={() => applyFilters({ page: filters.page - 1 })}
            >
              Previous
            </button>
            <span className="muted hint">
              Page {list.data.page} of {Math.max(1, Math.ceil(list.data.totalCount / list.data.pageSize))}
            </span>
            <button
              type="button"
              className="button secondary"
              disabled={filters.page * list.data.pageSize >= list.data.totalCount}
              onClick={() => applyFilters({ page: filters.page + 1 })}
            >
              Next
            </button>
          </div>
        </>
      )}
    </div>
  )
}
