import { useRef, useState, type ChangeEvent, type Dispatch, type FormEvent } from 'react'
import { ApiError, createDraft } from '../api/client'
import type { SessionAction } from '../lib/session'
import { ALLOWED_TYPES, validateImage } from '../lib/validateImage'
import { PhotoPreview } from './PhotoPreview'

interface Props {
  file: File | null
  /** The chosen photo already has a draft. */
  analyzed: boolean
  busy: boolean
  loggedOut: boolean
  dispatch: Dispatch<SessionAction>
}

export function UploadForm({ file, analyzed, busy, loggedOut, dispatch }: Props) {
  const [error, setError] = useState<string | null>(null)
  // State updates too late to stop a second submit in the same tick; a ref does not.
  const inFlight = useRef(false)

  function handleChange(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0]
    // Closing the file dialog without picking keeps the current photo.
    if (!selected) return
    const problem = validateImage(selected)
    setError(problem)
    if (!problem) {
      dispatch({ type: 'photoChosen', file: selected })
      return
    }
    // A rejected file does not throw away a photo that is already analyzed.
    if (!analyzed) dispatch({ type: 'photoChosen', file: null })
    // Clear it so that picking it again shows the message again.
    event.target.value = ''
  }

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    if (!file || inFlight.current) return
    if (analyzed) {
      dispatch({ type: 'goTo', view: 'review' })
      return
    }
    inFlight.current = true
    dispatch({ type: 'busy', busy: true })
    setError(null)
    try {
      const listing = await createDraft(file)
      dispatch({ type: 'drafted', listing, file, now: Date.now() })
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      inFlight.current = false
      dispatch({ type: 'busy', busy: false })
    }
  }

  return (
    <div className="upload">
      <h1>Sell it with facts you checked</h1>
      {loggedOut && (
        <p className="muted hint upload-note">Want to publish it? Log in before uploading your photo.</p>
      )}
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
          disabled={busy}
        />
        <label htmlFor="photo" className="button secondary">
          {file ? 'Change photo' : 'Choose a photo'}
        </label>
        <p className="muted hint">JPEG, PNG, or WebP, up to 5 MB</p>
        {error && <p role="alert">{error}</p>}
        <button type="submit" className="button primary" disabled={!file || busy}>
          {busy ? 'Analyzing photo…' : analyzed ? 'Continue review' : 'Analyze photo'}
        </button>
        {busy && (
          <p role="status" className="muted hint">
            This can take up to a minute.
          </p>
        )}
      </form>
    </div>
  )
}
