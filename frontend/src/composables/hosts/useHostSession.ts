import { type ComputedRef, computed, reactive, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { Host, HostId } from '../../types/hosts/host'
import type { TabId } from '../../types/tabs/tab'
import type { PasswordLogin } from '../../types/terminal/terminal'
import { useAwaitedTab } from '../tabs/useAwaitedTab'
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

/** Each host's connection in flight or failed. */
interface HostAttempts {
  connecting: Set<HostId>
  failures: Map<HostId, CallFailure>
  connectWith(password: string): Promise<void>
}

/** Shows the new tab only if the user is still looking at its prompt, untouched. */
function useArrivedTab(): (hostId: HostId, tabId: TabId, isStillAwaited: boolean) => void {
  const store = useHostStore()
  const tabs = useTabStore()
  return (hostId, tabId, isStillAwaited) => {
    const onItsPrompt = store.requested?.id === hostId && store.editing === null
    if (!isStillAwaited || !onItsPrompt) return
    store.dismissRequest()
    tabs.activate(tabId)
  }
}

/** The password goes straight to the service and is not kept. */
function loginOf({ id, name, address, port, user }: Host, password: string): PasswordLogin {
  return { hostId: id, label: name, address, port, user, password, size: initialSize }
}

type AttemptOutcomes = Pick<HostAttempts, 'connecting' | 'failures'>

/** Connects one host to a tab and records how it went. */
function useHostDialer(service: TerminalService, { connecting, failures }: AttemptOutcomes) {
  const openTab = useOpenSessionTab(service)
  const awaitTab = useAwaitedTab()
  const showArrived = useArrivedTab()
  return async (host: Host, password: string): Promise<void> => {
    connecting.add(host.id)
    failures.delete(host.id)
    const isStillAwaited = awaitTab()
    try {
      showArrived(host.id, await openTab(loginOf(host, password)), isStillAwaited())
    } catch (error) {
      failures.set(host.id, readCallFailure(error))
    } finally {
      isStillAwaited()
      connecting.delete(host.id)
    }
  }
}

/** Takes the password of the requested host, one request per host at a time. */
function useHostConnector(
  service: TerminalService,
  outcomes: AttemptOutcomes,
): HostAttempts['connectWith'] {
  const store = useHostStore()
  const dial = useHostDialer(service, outcomes)
  return async (password) => {
    const host = store.requested
    if (host && !outcomes.connecting.has(host.id)) await dial(host, password)
  }
}

/** Connects hosts, any number at once, and remembers each one's outcome. */
function useHostAttempts(service: TerminalService): HostAttempts {
  const connecting = reactive(new Set<HostId>())
  const failures = reactive(new Map<HostId, CallFailure>())
  const connectWith = useHostConnector(service, { connecting, failures })
  return { connecting, failures, connectWith }
}

/** A failure is forgotten on leaving its prompt; picking a tab leaves it. */
function useLeavingPrompt(attempts: HostAttempts): void {
  const store = useHostStore()
  const tabs = useTabStore()
  watch(
    () => store.requested,
    (_, previous) => {
      if (previous) attempts.failures.delete(previous.id)
    },
  )
  watch(
    () => tabs.selections,
    () => store.dismissRequest(),
  )
}

/**
 * Connecting from the host list: each connection gets a tab of its own, and
 * picking a tab puts the password prompt away.
 *
 * @example const { requested, connectWith } = useHostSession(terminalService)
 */
export function useHostSession(service: TerminalService): HostSessionState {
  const store = useHostStore()
  const attempts = useHostAttempts(service)
  const requested = computed(() => store.requested)
  const connecting = computed(
    () => !!requested.value && attempts.connecting.has(requested.value.id),
  )
  const failure = computed(
    () => (requested.value && attempts.failures.get(requested.value.id)) ?? null,
  )
  useLeavingPrompt(attempts)
  const { connectWith } = attempts
  return { requested, connecting, failure, connectWith, cancel: () => store.dismissRequest() }
}
