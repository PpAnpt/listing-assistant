import { useEffect, useReducer } from 'react'
import { Header } from './components/Header'
import { ResultPage } from './components/ResultPage'
import { ReviewPage } from './components/ReviewPage'
import { UploadForm } from './components/UploadForm'
import { hasDraftForPhoto, initialSession, sessionReducer } from './lib/session'

export default function App() {
  const [session, dispatch] = useReducer(sessionReducer, initialSession)
  const { view, file, draft, result, busy } = session

  // Each page starts at the top, even after scrolling down a long review.
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [view])

  return (
    <>
      <Header view={view} busy={busy} onSelect={(target) => dispatch({ type: 'goTo', view: target })} />
      <main>
        {view === 'copy' && result ? (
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
