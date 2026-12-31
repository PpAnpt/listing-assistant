import { VIEWS, type View } from '../lib/session'

const NAMES: Record<View, string> = { upload: 'Upload', review: 'Review', copy: 'Copy' }

interface Props {
  view: View
  busy: boolean
  onSelect: (view: View) => void
}

/** Where the seller is in the Upload > Review > Copy flow. */
export function Steps({ view, busy, onSelect }: Props) {
  const current = VIEWS.indexOf(view)
  return (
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
  )
}
