import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DatabaseLink } from '../../types/database/document'

const lostCodes = ['database.connection_lost', 'database.not_connected']

/**
 * Reads why a call over a connection failed, and marks the connection as lost if that is
 * why. The backend tells of a lost one by itself only when it goes through a server.
 *
 * @example document.failure = readLinkFailure(link, error)
 */
export function readLinkFailure(link: DatabaseLink, error: unknown): CallFailure {
  const failure = readCallFailure(error)
  if (link.state === 'open' && lostCodes.includes(failure.code)) link.state = 'lost'
  return failure
}
