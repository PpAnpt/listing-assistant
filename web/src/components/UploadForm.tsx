import { useState, type ChangeEvent, type FormEvent } from 'react'
import { ApiError, createDraft } from '../api/client'
import type { Listing } from '../api/types'
import { ALLOWED_TYPES, validateImage } from '../lib/validateImage'
import { PhotoPreview } from './PhotoPreview'

export function UploadForm({ onUploaded }: { onUploaded: (listing: Listing) => void }) {
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [uploading, setUploading] = useState(false)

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
    if (!file || uploading) return
    setUploading(true)
    setError(null)
    try {
      onUploaded(await createDraft(file))
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      setUploading(false)
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <label htmlFor="photo">Photo of your item (JPEG, PNG, or WebP, up to 5 MB)</label>
      <input
        id="photo"
        type="file"
        accept={ALLOWED_TYPES.join(',')}
        onChange={handleChange}
        disabled={uploading}
      />
      {file && <PhotoPreview file={file} />}
      {error && <p role="alert">{error}</p>}
      <button type="submit" disabled={!file || uploading}>
        {uploading ? 'Analyzing photo…' : 'Upload'}
      </button>
      {uploading && <p role="status">This can take up to a minute.</p>}
    </form>
  )
}
