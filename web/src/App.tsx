import { useState } from 'react'
import type { Listing } from './api/types'
import { UploadForm } from './components/UploadForm'

export default function App() {
  // Kept here so the review page (next task) can use it.
  const [listing, setListing] = useState<Listing | null>(null)

  return (
    <main>
      <h1>Listing Assistant</h1>
      {listing ? (
        <section>
          <h2>Draft created</h2>
          {listing.aiMode === 'mock' && <p>Mock mode: these are sample results, not from your photo.</p>}
          <ul>
            {listing.claims.map((claim) => (
              <li key={claim.id}>
                <strong>{claim.field.replaceAll('_', ' ')}</strong>: {claim.value ?? 'unknown'}
              </li>
            ))}
          </ul>
          <button type="button" onClick={() => setListing(null)}>
            Upload another photo
          </button>
        </section>
      ) : (
        <UploadForm onUploaded={setListing} />
      )}
    </main>
  )
}
