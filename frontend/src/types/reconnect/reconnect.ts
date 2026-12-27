import type { CallFailure } from '../../services/callFailure'

/** How the last try to reconnect a tab is going. A tab never tried has none. */
export interface ReconnectAttempt {
  connecting: boolean
  failure: CallFailure | null
}
