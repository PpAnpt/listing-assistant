import { useEffect, useReducer, useState } from 'react'
import { logout, me } from './api/client'
import { AuthPanel } from './components/AuthPanel'
import { Header } from './components/Header'
import { ResultPage } from './components/ResultPage'
import { ReviewPage } from './components/ReviewPage'
import { UploadForm } from './components/UploadForm'
import { initialAuthState, type AuthState } from './lib/auth'
import { hasDraftForPhoto, initialSession, sessionReducer } from './lib/session'

export default function App() {
  const [session, dispatch] = useReducer(sessionReducer, initialSession)
  const { view, file, draft, result, busy } = session

  const [auth, setAuth] = useState<AuthState>(initialAuthState)
  const [showAuthPanel, setShowAuthPanel] = useState(false)

  // Checks for an existing session once, on load.
  useEffect(() => {
    let cancelled = false
    me()
      .then((user) => {
        if (!cancelled) setAuth({ status: user ? 'authenticated' : 'anonymous', user })
      })
      .catch(() => {
        if (!cancelled) setAuth({ status: 'anonymous', user: null })
      })
    return () => {
      cancelled = true
    }
  }, [])

  async function handleLogout() {
    await logout()
    setAuth({ status: 'anonymous', user: null })
  }

  // Each page starts at the top, even after scrolling down a long review.
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [view, showAuthPanel])

  return (
    <>
      <Header
        view={view}
        busy={busy}
        onSelect={(target) => dispatch({ type: 'goTo', view: target })}
        auth={auth}
        onAccountClick={() => setShowAuthPanel(true)}
        onLogout={handleLogout}
      />
      <main>
        {showAuthPanel ? (
          <AuthPanel
            onSuccess={(user) => {
              setAuth({ status: 'authenticated', user })
              setShowAuthPanel(false)
            }}
            onCancel={() => setShowAuthPanel(false)}
          />
        ) : view === 'copy' && result ? (
          <ResultPage
            result={result}
            onBack={() => dispatch({ type: 'goTo', view: 'review' })}
            onRestart={() => dispatch({ type: 'restart' })}
          />
        ) : view === 'review' && draft ? (
          <ReviewPage session={session} draft={draft} dispatch={dispatch} />
        ) : (
          <UploadForm
            file={file}
            analyzed={hasDraftForPhoto(session)}
            busy={busy}
            dispatch={dispatch}
          />
        )}
      </main>
    </>
  )
}
