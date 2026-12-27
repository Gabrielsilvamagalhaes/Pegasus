import { type ComputedRef, computed, type Ref, ref, shallowRef, watch } from 'vue'
import type { CallFailure } from '../../services/callFailure'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host, HostId } from '../../types/hosts/host'
import { type TerminalConnection, useTerminalConnection } from '../terminal/useTerminalConnection'

/** Where the PTY starts. The terminal sends its real size as soon as it is drawn. */
const initialSize = { columns: 80, rows: 24 }

/** The session opened from the host list and the host waiting for its password. */
export interface HostSessionState
  extends Pick<TerminalConnection, 'session' | 'disconnect' | 'startOver'> {
  requested: ComputedRef<Host | null>
  /** Whether the requested host is the one connecting. */
  connecting: ComputedRef<boolean>
  /** The name of another host still connecting, which the requested one waits for. */
  waitingFor: ComputedRef<string | null>
  /** The failure of the requested host, never of another. */
  failure: ComputedRef<CallFailure | null>
  connectWith(password: string): Promise<void>
  /** Drops the request. While another host connects, goes back to that one. */
  cancel(): void
}

interface ConnectionAttempts {
  connectingHost: Readonly<Ref<Host | null>>
  failedHost: Ref<HostId | null>
  connectWith(password: string): Promise<void>
}

/** Connects one host at a time and remembers which one each outcome is about. */
function useConnectionAttempts(connection: TerminalConnection): ConnectionAttempts {
  const store = useHostStore()
  const connectingHost = shallowRef<Host | null>(null)
  const failedHost = ref<HostId | null>(null)

  /** The password goes straight to the service and is not kept. */
  async function connectWith(password: string): Promise<void> {
    const host = store.requested
    if (!host || connectingHost.value) return
    connectingHost.value = host
    const { address, port, user } = host
    await connection.connect({ address, port, user, password, size: initialSize })
    connectingHost.value = null
    if (connection.failure.value) failedHost.value = host.id
    else if (store.requested?.id === host.id) store.dismissRequest()
  }

  return { connectingHost, failedHost, connectWith }
}

/** What the screen says about the requested host, apart from any other. */
function useRequestedHost(connection: TerminalConnection, attempts: ConnectionAttempts) {
  const store = useHostStore()
  const requested = computed(() => store.requested)
  const connecting = computed(
    () => !!requested.value && requested.value.id === attempts.connectingHost.value?.id,
  )
  const waitingFor = computed(() =>
    requested.value && !connecting.value ? (attempts.connectingHost.value?.name ?? null) : null,
  )
  const failure = computed(() =>
    requested.value?.id === attempts.failedHost.value ? connection.failure.value : null,
  )
  return { requested, connecting, waitingFor, failure }
}

/**
 * The session opened from the host list. The host the user clicked waits in
 * the store until its password is typed, or until the live session ends.
 *
 * @example const { requested, connectWith } = useHostSession(terminalService)
 */
export function useHostSession(service: TerminalService): HostSessionState {
  const store = useHostStore()
  const connection = useTerminalConnection(service)
  const attempts = useConnectionAttempts(connection)
  const shown = useRequestedHost(connection, attempts)

  watch(shown.requested, () => {
    attempts.failedHost.value = null
    if (connection.session.value?.endReason) connection.startOver()
  })

  function cancel(): void {
    const pending = attempts.connectingHost.value
    if (pending && pending.id !== store.requested?.id) store.requestConnect(pending)
    else store.dismissRequest()
  }

  const { session, disconnect, startOver } = connection
  const { connectWith } = attempts
  return { ...shown, session, connectWith, cancel, disconnect, startOver }
}
