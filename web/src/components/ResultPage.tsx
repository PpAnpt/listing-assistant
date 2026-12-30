import type { ConfirmResponse } from '../api/types'
import { CopyCard } from './CopyCard'

interface Props {
  result: ConfirmResponse
  onBack: () => void
  onRestart: () => void
}

export function ResultPage({ result, onBack, onRestart }: Props) {
  return (
    <section className="upload result">
      <button type="button" className="button secondary back" onClick={onBack}>
        Back
      </button>
      <h1>Your listing is ready</h1>
      <CopyCard name="Title" text={result.title} />
      <CopyCard name="Description" text={result.description} />
      <button type="button" className="button primary" onClick={onRestart}>
        List another item
      </button>
    </section>
  )
}
