import { useState } from 'react'
import type { ConfirmResponse, Listing } from './api/types'
import { Header } from './components/Header'
import { ReviewPage } from './components/ReviewPage'
import { UploadForm } from './components/UploadForm'

export default function App() {
  const [draft, setDraft] = useState<{ listing: Listing; file: File } | null>(null)
  const [result, setResult] = useState<ConfirmResponse | null>(null)

  return (
    <>
      <Header step={result ? 3 : draft ? 2 : 1} />
      <main>
        {result ? (
          <section className="upload">
            <h1>Your listing is ready</h1>
            <div className="card">
              <h2>{result.title}</h2>
              <p className="description">{result.description}</p>
            </div>
          </section>
        ) : draft ? (
          <ReviewPage listing={draft.listing} file={draft.file} onConfirmed={setResult} />
        ) : (
          <UploadForm onUploaded={(listing, file) => setDraft({ listing, file })} />
        )}
      </main>
    </>
  )
}
