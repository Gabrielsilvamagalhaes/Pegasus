import { reactive } from 'vue'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import type { ReconnectService } from './reconnectService'

/** The part of the Wails event API this service uses. */
export interface EndedEventSource {
  On(
    name: 'terminal:ended',
    listener: (event: { data: { sessionId: string; unanswered?: boolean } }) => void,
  ): () => void
}

/**
 * Listens from the start of the window, so no end is missed: a tab only asks
 * after its session ended.
 *
 * @example createWailsReconnectService(Events).wasUnanswered(tab.sessionId)
 */
export function createWailsReconnectService(events: EndedEventSource): ReconnectService {
  const unanswered = reactive(new Set<TerminalSessionId>())
  events.On('terminal:ended', ({ data }) => {
    if (data.unanswered) unanswered.add(data.sessionId)
  })
  return { wasUnanswered: (id) => unanswered.has(id) }
}
