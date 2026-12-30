import { useEffect, useRef } from 'react'
import { VIEWS, type View } from '../lib/session'

const NAMES: Record<View, string> = { upload: 'Upload', review: 'Review', copy: 'Copy' }

interface Props {
  view: View
  busy: boolean
  onSelect: (view: View) => void
}

export function Header({ view, busy, onSelect }: Props) {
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
    </header>
  )
}
