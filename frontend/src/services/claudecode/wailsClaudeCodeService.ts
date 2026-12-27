import { type ClaudeCodeRegistration, registrationStates } from '../../types/claudecode/claudeCode'
import type { Unsubscribe } from '../terminal/terminalService'
import type { ClaudeCodeService } from './claudeCodeService'

/** How often the backend is asked whether an agent is connected. */
export const agentConnectionPollMs = 2000

/** As the backend sends it: the generated type of `state` is not this union. */
export type SentRegistration = Omit<ClaudeCodeRegistration, 'state'> & { state: string }

/** The functions of ClaudeCodeService in internal/app that this service uses. */
export interface ClaudeCodeBindings {
  Registration(): PromiseLike<SentRegistration>
  Register(): PromiseLike<void>
  Unregister(): PromiseLike<void>
  Replace(seen: string): PromiseLike<void>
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
    registration: async () => readRegistration(await bindings.Registration()),
    register: async () => bindings.Register(),
    unregister: async () => bindings.Unregister(),
    replace: async (seen) => bindings.Replace(seen),
    watchAgentConnection: (listener) => pollConnection(bindings, timers, listener),
  }
}

/** A state this version does not know is never taken for a registration. */
function readRegistration(sent: SentRegistration): ClaudeCodeRegistration {
  const state = registrationStates.find((known) => known === sent.state) ?? 'unknown'
  return { ...sent, state }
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
