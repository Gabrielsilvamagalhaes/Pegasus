import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'
import type { Unsubscribe } from '../terminal/terminalService'
import type { ClaudeCodeService } from './claudeCodeService'

/** How often the backend is asked whether an agent is connected. */
export const agentConnectionPollMs = 2000

/** The functions of ClaudeCodeService in internal/app that this service uses. */
export interface ClaudeCodeBindings {
  Registration(): PromiseLike<ClaudeCodeRegistration>
  Register(): PromiseLike<void>
  Unregister(): PromiseLike<void>
  AgentConnected(): PromiseLike<boolean>
}

/** The timers of the window. */
export interface IntervalTimers {
  setInterval(tick: () => void, milliseconds: number): number
  clearInterval(id: number): void
}

/**
 * Creates the ClaudeCodeService that talks to the Go backend. The backend
 * sends no event when an agent comes or goes, so the connection is polled.
 *
 * @example createWailsClaudeCodeService(claudeCodeBindings, window)
 */
export function createWailsClaudeCodeService(
  bindings: ClaudeCodeBindings,
  timers: IntervalTimers,
): ClaudeCodeService {
  return {
    registration: async () => bindings.Registration(),
    register: async () => bindings.Register(),
    unregister: async () => bindings.Unregister(),
    watchAgentConnection: (listener) => pollConnection(bindings, timers, listener),
  }
}

function pollConnection(
  bindings: ClaudeCodeBindings,
  timers: IntervalTimers,
  listener: (connected: boolean) => void,
): Unsubscribe {
  let stopped = false
  async function ask(): Promise<void> {
    // A call that fails says nothing new: the next tick asks again.
    const connected = await Promise.resolve(bindings.AgentConnected()).catch(() => null)
    if (!stopped && connected !== null) listener(connected)
  }
  void ask()
  const id = timers.setInterval(() => void ask(), agentConnectionPollMs)
  return () => {
    stopped = true
    timers.clearInterval(id)
  }
}
