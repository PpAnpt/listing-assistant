import { useEffect, useReducer, useState } from 'react'
import { logout, me } from './api/client'
import { AuthPanel } from './components/AuthPanel'
import { Header, type Tab } from './components/Header'
import { MarketPage } from './components/MarketPage'
import { ProfilePage } from './components/ProfilePage'
import { ResultPage } from './components/ResultPage'
import { ReviewPage } from './components/ReviewPage'
import { Steps } from './components/Steps'
import { UploadForm } from './components/UploadForm'
import { initialAuthState, type AuthState } from './lib/auth'
import { hasDraftForPhoto, initialSession, sessionReducer } from './lib/session'

export default function App() {
  const [session, dispatch] = useReducer(sessionReducer, initialSession)
  const { view, file, draft, result, busy } = session

  const [auth, setAuth] = useState<AuthState>(initialAuthState)
  const [tab, setTab] = useState<Tab>('market')
  /** The login panel opened from the header, on top of the current tab. */
  const [showLogin, setShowLogin] = useState(false)
  /** Changing it starts the marketplace again from the list. */
  const [marketVisit, setMarketVisit] = useState(0)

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

  function selectTab(next: Tab) {
    setShowLogin(false)
    setTab(next)
    if (next === 'market') setMarketVisit((n) => n + 1)
  }

  // Each page starts at the top, even after scrolling down a long review.
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [view, tab, showLogin])

  const needsLogin = showLogin || (tab === 'profile' && auth.status === 'anonymous')
  const selling = tab === 'sell' && !showLogin

  return (
    <>
      <Header
        current={showLogin ? null : tab}
        onSelect={selectTab}
        auth={auth}
        onLogin={() => setShowLogin(true)}
        onLogout={handleLogout}
      />
      <main>
        {needsLogin ? (
          <AuthPanel
            onSuccess={(user) => {
              setAuth({ status: 'authenticated', user })
              setShowLogin(false)
            }}
            // Profile has nothing to show logged out, so cancelling there goes to the marketplace.
            onCancel={() => (showLogin && tab !== 'profile' ? setShowLogin(false) : selectTab('market'))}
          />
        ) : tab === 'market' ? (
          <MarketPage key={marketVisit} />
        ) : tab === 'profile' ? (
          auth.user ? (
            <ProfilePage key={auth.user.id} displayName={auth.user.displayName} />
          ) : (
            <p className="muted upload">Loading…</p>
          )
        ) : null}

        {/* Hidden rather than removed, so another tab does not lose a draft, an error message
            or a typed price. */}
        <div hidden={!selling}>
          <Steps view={view} busy={busy} onSelect={(target) => dispatch({ type: 'goTo', view: target })} />
          {view === 'copy' && result ? (
            <ResultPage
              result={result}
              active={selling}
              userId={auth.user?.id}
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
              loggedOut={auth.status === 'anonymous'}
              dispatch={dispatch}
            />
          )}
        </div>
      </main>
    </>
  )
}
