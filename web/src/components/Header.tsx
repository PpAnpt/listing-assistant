import { useEffect, useRef } from 'react'
import type { AuthState } from '../lib/auth'

export type Tab = 'market' | 'sell' | 'profile'

const TABS: { tab: Tab; label: string }[] = [
  { tab: 'market', label: 'Marketplace' },
  { tab: 'sell', label: 'Sell' },
  { tab: 'profile', label: 'Profile' },
]

interface Props {
  /** Null while the login panel opened from "Log in" is showing. */
  current: Tab | null
  onSelect: (tab: Tab) => void
  auth: AuthState
  onLogin: () => void
  onLogout: () => void
}

export function Header({ current, onSelect, auth, onLogin, onLogout }: Props) {
  const ref = useRef<HTMLElement>(null)

  // The header is two lines on narrow screens, so CSS gets its real height.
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
      <nav className="tabs" aria-label="Main">
        {TABS.map(({ tab, label }) => (
          <button
            key={tab}
            type="button"
            className="tab"
            aria-current={tab === current ? 'page' : undefined}
            onClick={() => onSelect(tab)}
          >
            {label}
          </button>
        ))}
      </nav>
      <div className="account">
        {auth.status === 'authenticated' ? (
          <button type="button" className="button secondary" onClick={onLogout}>
            Log out
          </button>
        ) : auth.status === 'anonymous' ? (
          <button type="button" className="button secondary" onClick={onLogin}>
            Log in
          </button>
        ) : null}
      </div>
    </header>
  )
}
