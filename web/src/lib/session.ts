// Everything that has to survive switching pages. No React here so it can be unit tested.
import type { ConfirmResponse, Listing } from '../api/types'
import { needsValue, type Decision, type Decisions } from './review'

export type View = 'upload' | 'review' | 'copy'

export const VIEWS: View[] = ['upload', 'review', 'copy']

export interface Draft {
  listing: Listing
  file: File
  /** When the draft was created, for secondsSpent. */
  startedAt: number
}

export interface Session {
  view: View
  /** The photo on the upload page. It can differ from the draft's photo until analyzed. */
  file: File | null
  draft: Draft | null
  decisions: Decisions
  /** Text typed per claim id, kept even while another action is selected. */
  texts: Record<string, string | undefined>
  result: ConfirmResponse | null
  /** True while uploading or confirming. */
  busy: boolean
}

export type SessionAction =
  | { type: 'photoChosen'; file: File | null }
  | { type: 'drafted'; listing: Listing; file: File; now: number }
  | { type: 'decided'; id: string; decision: Decision }
  | { type: 'typed'; id: string; text: string }
  | { type: 'confirmed'; result: ConfirmResponse }
  | { type: 'busy'; busy: boolean }
  | { type: 'goTo'; view: View }
  | { type: 'restart' }

export const initialSession: Session = {
  view: 'upload',
  file: null,
  draft: null,
  decisions: {},
  texts: {},
  result: null,
  busy: false,
}

/** True if the chosen photo has already been analyzed, so the AI must not run again. */
export function hasDraftForPhoto(session: Session): boolean {
  return session.draft !== null && session.draft.file === session.file
}

export function sessionReducer(session: Session, action: SessionAction): Session {
  switch (action.type) {
    case 'photoChosen':
      return { ...session, file: action.file }
    case 'drafted':
      return {
        ...initialSession,
        view: 'review',
        file: action.file,
        draft: { listing: action.listing, file: action.file, startedAt: action.now },
      }
    case 'decided':
      if (session.result) return session
      return { ...session, decisions: { ...session.decisions, [action.id]: action.decision } }
    case 'typed': {
      if (session.result) return session
      const texts = { ...session.texts, [action.id]: action.text }
      const current = session.decisions[action.id]
      if (!current || !needsValue(current.action)) return { ...session, texts }
      const decisions = { ...session.decisions, [action.id]: { ...current, value: action.text } }
      return { ...session, texts, decisions }
    }
    case 'confirmed':
      return { ...session, result: action.result, view: 'copy' }
    case 'busy':
      return { ...session, busy: action.busy }
    case 'goTo':
      if (session.busy) return session
      if (action.view === 'upload') {
        // A confirmed listing is finished: going to the first step starts a new one.
        return session.result ? initialSession : { ...session, view: 'upload' }
      }
      if (action.view === 'review') {
        return hasDraftForPhoto(session) ? { ...session, view: 'review' } : session
      }
      return session.result ? { ...session, view: 'copy' } : session
    case 'restart':
      return initialSession
  }
}
