import { useEffect, useReducer } from 'react'
import { hasDraftForPhoto, initialSession, sessionReducer } from '../lib/session'
import { ResultPage } from './ResultPage'
import { ReviewPage } from './ReviewPage'
import { Steps } from './Steps'
import { UploadForm } from './UploadForm'

interface Props {
  /** The tab is on screen. It stays mounted, hidden, while another tab is open. */
  active: boolean
  userId: string | undefined
  loggedOut: boolean
}

/** The Upload > Review > Copy flow. Everything about the listing in progress lives in here, so
 * giving it a new key throws all of it away, including answers to requests still on their way. */
export function SellTab({ active, userId, loggedOut }: Props) {
  const [session, dispatch] = useReducer(sessionReducer, initialSession)
  const { view, file, draft, result, busy } = session

  // Each step starts at the top, even after scrolling down a long review.
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [view])

  return (
    <div hidden={!active}>
      <Steps view={view} busy={busy} onSelect={(target) => dispatch({ type: 'goTo', view: target })} />
      {view === 'copy' && result ? (
        <ResultPage
          result={result}
          active={active}
          userId={userId}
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
          loggedOut={loggedOut}
          dispatch={dispatch}
        />
      )}
    </div>
  )
}
