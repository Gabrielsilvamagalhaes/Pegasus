import { type CallFailure, readCallFailure } from '../callFailure'

/** How a try to log in again ended, when it did not open a session. */
export type FailedLogin =
  | { kind: 'unreachable' }
  /** Only the user can go on: nothing is saved that the server could take. */
  | { kind: 'needs_secret'; secretKind: string }
  | { kind: 'cancelled' }
  | { kind: 'refused'; failure: CallFailure }

/** What another try can change. All else would be refused again, or asks the user again. */
const passingFailures: readonly string[] = [
  'terminal.unreachable',
  'terminal.shell_timeout',
  'terminal.unknown',
  'failure.unknown',
]

/** The user closed the question, or nobody was there to answer it. */
const cancelledFailures: readonly string[] = ['credentials.cancelled', 'credentials.unanswered']

/**
 * Tells what to do about a call that failed to open a session.
 *
 * @example const outcome = readFailedLogin(error); if (outcome.kind === 'unreachable') retry()
 */
export function readFailedLogin(error: unknown): FailedLogin {
  const failure = readCallFailure(error)
  const { code, params } = failure
  if (passingFailures.includes(code)) return { kind: 'unreachable' }
  if (cancelledFailures.includes(code)) return { kind: 'cancelled' }
  if (code === 'reconnect.credential_needed') {
    return { kind: 'needs_secret', secretKind: params.kind ?? 'password' }
  }
  return { kind: 'refused', failure }
}
