import { useEffect, useState } from 'react'
import type { ConfirmResponse, Listing } from './api/types'
import { Header } from './components/Header'
import { ResultPage } from './components/ResultPage'
import { ReviewPage } from './components/ReviewPage'
import { UploadForm } from './components/UploadForm'

export default function App() {
  const [draft, setDraft] = useState<{ listing: Listing; file: File } | null>(null)
  const [result, setResult] = useState<ConfirmResponse | null>(null)
  const step = result ? 3 : draft ? 2 : 1

  // Each step starts at the top, even after scrolling down a long review.
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [step])

  // Leaving a page unmounts it, so this clears the photo, the choices, and the result.
  function restart() {
    setDraft(null)
    setResult(null)
  }

  return (
    <>
      <Header step={step} />
      <main>
        {result ? (
          <ResultPage result={result} onRestart={restart} />
        ) : draft ? (
          <ReviewPage listing={draft.listing} file={draft.file} onConfirmed={setResult} />
        ) : (
          <UploadForm onUploaded={(listing, file) => setDraft({ listing, file })} />
        )}
      </main>
    </>
  )
}
