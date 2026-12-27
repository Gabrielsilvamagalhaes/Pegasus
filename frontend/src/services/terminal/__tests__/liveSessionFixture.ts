import type { LiveSession } from '../../../types/terminal/terminal'

/** A registered session of the user, overridable field by field. */
export function liveSession(sessionId: string, over: Partial<LiveSession> = {}): LiveSession {
  const target = { address: '10.0.0.1', port: 22, user: 'root' }
  return { sessionId, hostId: '', label: '', opener: 'user', ...target, ...over }
}
