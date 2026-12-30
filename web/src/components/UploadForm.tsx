import { useRef, useState, type ChangeEvent, type FormEvent } from 'react'
import { ApiError, createDraft } from '../api/client'
import type { Listing } from '../api/types'
import { ALLOWED_TYPES, validateImage } from '../lib/validateImage'
import { PhotoPreview } from './PhotoPreview'

export function UploadForm({ onUploaded }: { onUploaded: (listing: Listing, file: File) => void }) {
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [uploading, setUploading] = useState(false)
  // State updates too late to stop a second submit in the same tick; a ref does not.
  const inFlight = useRef(false)

  function handleChange(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0] ?? null
    const problem = selected && validateImage(selected)
    setError(problem)
    setFile(problem ? null : selected)
    // Clear a rejected file so that picking it again shows the message again.
    if (problem) event.target.value = ''
  }

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    if (!file || inFlight.current) return
    inFlight.current = true
    setUploading(true)
    setError(null)
    try {
      onUploaded(await createDraft(file), file)
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      inFlight.current = false
      setUploading(false)
    }
  }

  return (
    <div className="upload">
      <h1>Sell it with facts you checked</h1>
      <form className="card upload-card" onSubmit={handleSubmit}>
        {file ? (
          <PhotoPreview file={file} />
        ) : (
          <div className="photo-frame">
            <p className="muted">No photo selected</p>
          </div>
        )}
        <input
          id="photo"
          className="visually-hidden"
          type="file"
          accept={ALLOWED_TYPES.join(',')}
          onChange={handleChange}
          disabled={uploading}
        />
        <label htmlFor="photo" className="button secondary">
          {file ? 'Change photo' : 'Choose a photo'}
        </label>
        <p className="muted hint">JPEG, PNG, or WebP, up to 5 MB</p>
        {error && <p role="alert">{error}</p>}
        <button type="submit" className="button primary" disabled={!file || uploading}>
          {uploading ? 'Analyzing photo…' : 'Analyze photo'}
        </button>
        {uploading && (
          <p role="status" className="muted hint">
            This can take up to a minute.
          </p>
        )}
      </form>
    </div>
  )
}
