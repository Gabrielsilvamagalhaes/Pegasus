import { reactive } from 'vue'
import type { PasswordLogin, TerminalSessionId } from '../../types/terminal/terminal'
import type { LostTerminal, ReconnectService } from './reconnectService'

/** The functions Wails generates for ReconnectService in internal/app. */
export interface ReconnectBindings {
  ReconnectHost(id: string, lost: LostTerminal, secret: string): PromiseLike<string>
  AskAndReconnectHost(id: string, lost: LostTerminal): PromiseLike<string>
  ReconnectTyped(login: PasswordLogin, lost: LostTerminal): PromiseLike<string>
  CheckServer(address: string, port: number): PromiseLike<void>
}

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
 * @example createWailsReconnectService(reconnectBindings, Events).wasUnanswered(tab.sessionId)
 */
export function createWailsReconnectService(
  bindings: ReconnectBindings,
  events: EndedEventSource,
): ReconnectService {
  const unanswered = reactive(new Set<TerminalSessionId>())
  events.On('terminal:ended', ({ data }) => {
    if (data.unanswered) unanswered.add(data.sessionId)
  })
  return {
    wasUnanswered: (id) => unanswered.has(id),
    reconnectHost: async (id, lost, secret = '') => bindings.ReconnectHost(id, lost, secret),
    askAndReconnectHost: async (id, lost) => bindings.AskAndReconnectHost(id, lost),
    reconnectTyped: async (login, lost) => bindings.ReconnectTyped(login, lost),
    checkServer: async ({ address, port }) => bindings.CheckServer(address, port),
  }
}
