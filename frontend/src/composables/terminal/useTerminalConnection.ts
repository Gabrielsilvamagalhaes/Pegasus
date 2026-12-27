import { type Ref, readonly, ref, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TerminalService, Unsubscribe } from '../../services/terminal/terminalService'
import type {
  PasswordLogin,
  TerminalEndReason,
  TerminalSessionId,
  TerminalTarget,
} from '../../types/terminal/terminal'

/** An open or ended session. `endReason` stays null while it is live. */
export interface TerminalSession {
  id: TerminalSessionId
  target: TerminalTarget
  endReason: TerminalEndReason | null
}

/** State and actions of one connection at a time. */
export interface TerminalConnection {
  session: Readonly<Ref<TerminalSession | null>>
  connecting: Readonly<Ref<boolean>>
  failure: Readonly<Ref<CallFailure | null>>
  connect(login: PasswordLogin): Promise<void>
  /** Ends the session, whose last screen stays until `startOver`. */
  disconnect(): Promise<void>
  /** Forgets an ended session. */
  startOver(): void
}

/**
 * Opens, watches and ends a session. The password goes straight to the
 * service: only the target is kept.
 *
 * @example const { session, connect } = useTerminalConnection(injectRequired(terminalServiceKey))
 */
export function useTerminalConnection(service: TerminalService): TerminalConnection {
  const session = shallowRef<TerminalSession | null>(null)
  const connecting = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  let stopWatching: Unsubscribe = () => {}

  function watchEnd(id: TerminalSessionId): void {
    stopWatching = service.onEnded(id, (endReason) => {
      stopWatching()
      if (session.value?.id === id) session.value = { ...session.value, endReason }
    })
  }

  async function connect(login: PasswordLogin): Promise<void> {
    connecting.value = true
    failure.value = null
    try {
      const id = await service.openWithPassword(login)
      watchEnd(id)
      const { address, port, user } = login
      session.value = { id, target: { address, port, user }, endReason: null }
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      connecting.value = false
    }
  }

  async function disconnect(): Promise<void> {
    if (session.value) await service.close(session.value.id)
  }

  function startOver(): void {
    session.value = null
  }

  return {
    session: readonly(session) as Readonly<Ref<TerminalSession | null>>,
    connecting: readonly(connecting),
    failure: readonly(failure) as Readonly<Ref<CallFailure | null>>,
    connect,
    disconnect,
    startOver,
  }
}
