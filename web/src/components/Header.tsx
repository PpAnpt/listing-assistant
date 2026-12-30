import { useEffect, useRef } from 'react'
import type { AuthState } from '../lib/auth'
import { VIEWS, type View } from '../lib/session'

const NAMES: Record<View, string> = { upload: 'Upload', review: 'Review', copy: 'Copy' }

interface Props {
  view: View
  busy: boolean
  onSelect: (view: View) => void
  auth: AuthState
  onAccountClick: () => void
  onLogout: () => void
  onMyListingsClick: () => void
  onMarketClick: () => void
}

export function Header({
  view,
  busy,
  onSelect,
  auth,
  onAccountClick,
  onLogout,
  onMyListingsClick,
  onMarketClick,
}: Props) {
  const current = VIEWS.indexOf(view)
  const ref = useRef<HTMLElement>(null)

  // The header wraps onto two lines on narrow screens, so CSS gets its real height.
  useEffect(() => {
    const header = ref.current
    if (!header) return
    const observer = new ResizeObserver(() => {
      document.documentElement.style.setProperty('--header-height', `${header.offsetHeight}px`)
    })
    observer.observe(header)
    return () => observer.disconnect()
  }, [])

  return (
    <header className="header" ref={ref}>
      <span className="brand">Listing Assistant</span>
      <ol className="steps">
        {VIEWS.map((step, index) => (
          <li key={step}>
            {/* Only steps that are behind the current one can be opened. */}
            <button
              type="button"
              aria-current={index === current ? 'step' : undefined}
              disabled={busy || index >= current}
              onClick={() => onSelect(step)}
            >
              <span className="step-number">{index + 1}</span> {NAMES[step]}
            </button>
          </li>
        ))}
      </ol>
      <div className="account">
        <button type="button" className="button secondary" onClick={onMarketClick}>
          Marketplace
        </button>
        {auth.status === 'authenticated' && auth.user ? (
          <>
            <span className="muted hint">{auth.user.displayName}</span>
            <button type="button" className="button secondary" onClick={onMyListingsClick}>
              My listings
            </button>
            <button type="button" className="button secondary" onClick={onLogout}>
              Log out
            </button>
          </>
        ) : auth.status === 'anonymous' ? (
          <button type="button" className="button secondary" onClick={onAccountClick}>
            Log in
          </button>
        ) : null}
      </div>
    </header>
  )
}
