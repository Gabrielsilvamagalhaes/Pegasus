import { type ComputedRef, computed, reactive, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { Host, HostId } from '../../types/hosts/host'
import { useOpenSessionTab } from '../tabs/useOpenSessionTab'

/** Where the PTY starts. The terminal sends its real size as soon as it is drawn. */
const initialSize = { columns: 80, rows: 24 }

/** The host picked in the list, waiting for its password. */
export interface HostSessionState {
  requested: ComputedRef<Host | null>
  /** Whether the requested host is connecting. */
  connecting: ComputedRef<boolean>
  /** The failure of the requested host, never of another. */
  failure: ComputedRef<CallFailure | null>
  connectWith(password: string): Promise<void>
  cancel(): void
}

/** Connects hosts, any number at once, and remembers each one's outcome. */
function useHostAttempts(service: TerminalService) {
  const store = useHostStore()
  const tabs = useTabStore()
  const openTab = useOpenSessionTab(service)
  const connecting = reactive(new Set<HostId>())
  const failures = reactive(new Map<HostId, CallFailure>())

  /** Shows the new tab only if the user is still waiting for it. */
  function showIfAwaited(hostId: HostId, tabId: string): void {
    if (store.requested?.id !== hostId) return
    store.dismissRequest()
    tabs.activate(tabId)
  }

  /** The password goes straight to the service and is not kept. */
  async function connectWith(password: string): Promise<void> {
    const host = store.requested
    if (!host || connecting.has(host.id)) return
    connecting.add(host.id)
    failures.delete(host.id)
    const { id: hostId, name: label, address, port, user } = host
    const login = { hostId, label, address, port, user, password, size: initialSize }
    try {
      showIfAwaited(hostId, await openTab(login))
    } catch (error) {
      failures.set(hostId, readCallFailure(error))
    } finally {
      connecting.delete(hostId)
    }
  }

  return { connecting, failures, connectWith }
}

/**
 * Connecting from the host list: each connection gets a tab of its own, and
 * picking a tab puts the password prompt away.
 *
 * @example const { requested, connectWith } = useHostSession(terminalService)
 */
export function useHostSession(service: TerminalService): HostSessionState {
  const store = useHostStore()
  const tabs = useTabStore()
  const attempts = useHostAttempts(service)
  const requested = computed(() => store.requested)
  const connecting = computed(
    () => !!requested.value && attempts.connecting.has(requested.value.id),
  )
  const failure = computed(
    () => (requested.value && attempts.failures.get(requested.value.id)) ?? null,
  )

  watch(requested, (_, previous) => {
    if (previous) attempts.failures.delete(previous.id)
  })
  watch(
    () => tabs.selections,
    () => store.dismissRequest(),
  )

  const { connectWith } = attempts
  return { requested, connecting, failure, connectWith, cancel: () => store.dismissRequest() }
}
