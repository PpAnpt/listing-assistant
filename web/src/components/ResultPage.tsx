import type { ConfirmResponse } from '../api/types'
import { CopyCard } from './CopyCard'

export function ResultPage({ result, onRestart }: { result: ConfirmResponse; onRestart: () => void }) {
  return (
    <section className="upload result">
      <h1>Your listing is ready</h1>
      <CopyCard name="Title" text={result.title} />
      <CopyCard name="Description" text={result.description} />
      <button type="button" className="button primary" onClick={onRestart}>
        List another item
      </button>
    </section>
  )
}
