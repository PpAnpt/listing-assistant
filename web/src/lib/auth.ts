import type { User } from '../api/types'

export type AuthStatus = 'loading' | 'anonymous' | 'authenticated'

export interface AuthState {
  status: AuthStatus
  user: User | null
}

export const initialAuthState: AuthState = { status: 'loading', user: null }
