import { useState, type FormEvent } from 'react'
import { ApiError, login, register } from '../api/client'
import type { User } from '../api/types'

type Mode = 'login' | 'register'

interface Props {
  onSuccess: (user: User) => void
  onCancel: () => void
}

export function AuthPanel({ onSuccess, onCancel }: Props) {
  const [mode, setMode] = useState<Mode>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const user =
        mode === 'login' ? await login({ email, password }) : await register({ email, password, displayName })
      onSuccess(user)
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : 'Something went wrong. Please try again.')
    } finally {
      setBusy(false)
    }
  }

  function toggleMode() {
    setMode((current) => (current === 'login' ? 'register' : 'login'))
    setError(null)
  }

  return (
    <div className="upload">
      <h1>{mode === 'login' ? 'Log in' : 'Create an account'}</h1>
      <form className="card upload-card auth-card" onSubmit={handleSubmit}>
        <div className="field">
          <label htmlFor="auth-email">Email</label>
          <input
            id="auth-email"
            type="email"
            autoComplete="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            disabled={busy}
            required
          />
        </div>
        {mode === 'register' && (
          <div className="field">
            <label htmlFor="auth-name">Display name</label>
            <input
              id="auth-name"
              type="text"
              autoComplete="name"
              value={displayName}
              onChange={(event) => setDisplayName(event.target.value)}
              disabled={busy}
              required
            />
          </div>
        )}
        <div className="field">
          <label htmlFor="auth-password">Password</label>
          <input
            id="auth-password"
            type="password"
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            minLength={8}
            maxLength={72}
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            disabled={busy}
            required
          />
        </div>
        {error && <p role="alert">{error}</p>}
        <button type="submit" className="button primary auth-submit" disabled={busy}>
          {busy ? 'Please wait…' : mode === 'login' ? 'Log in' : 'Create account'}
        </button>
        <p>
          {mode === 'login' ? 'Need an account?' : 'Already have an account?'}{' '}
          <button type="button" className="link-button" onClick={toggleMode} disabled={busy}>
            {mode === 'login' ? 'Register' : 'Log in'}
          </button>
        </p>
        <button type="button" className="button secondary" onClick={onCancel} disabled={busy}>
          Cancel
        </button>
      </form>
    </div>
  )
}
