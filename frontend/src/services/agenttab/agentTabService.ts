import type { InjectionKey } from 'vue'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/** What agents do to the tabs of their sessions. */
export interface AgentTabService {
  /** Told when an agent closed its session, which has ended by then. */
  onClosedByAgent(listener: (id: TerminalSessionId) => void): Unsubscribe
}

/** The part of the Wails event API this service uses. */
export interface AgentTabEventSource {
  On(
    name: 'session:closed-by-agent',
    listener: (event: { data: { sessionId: string } }) => void,
  ): () => void
}

/**
 * Creates the AgentTabService that listens to the Go backend.
 *
 * @example createWailsAgentTabService(Events)
 */
export function createWailsAgentTabService(events: AgentTabEventSource): AgentTabService {
  return {
    onClosedByAgent: (listener) =>
      events.On('session:closed-by-agent', ({ data }) => listener(data.sessionId)),
  }
}

/**
 * Injects the agent tab service.
 *
 * @example const service = injectRequired(agentTabServiceKey)
 */
export const agentTabServiceKey: InjectionKey<AgentTabService> = Symbol('AgentTabService')
