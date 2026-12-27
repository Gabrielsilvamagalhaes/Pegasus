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
  /** Whether the requested host's session opened while the prompt stayed. */
  connected: ComputedRef<boolean>
  showSession(): void
  connectWith(password: string): Promise<void>
  cancel(): void
}

/** Each host's connection in flight or failed. */
interface HostAttempts {
  connecting: Set<HostId>
  failures: Map<HostId, CallFailure>
  /** Sessions opened that did not show themselves. */
  arrived: Map<HostId, TabId>
  connectWith(password: string): Promise<void>
}

/**
 * Shows the new tab only if the user is still looking at its prompt, untouched.
 * Otherwise a prompt of the same host says so, and no terminal takes the keys.
 */
function useArrivedTab(arrived: HostAttempts['arrived']) {
  const store = useHostStore()
  const tabs = useTabStore()
  return (hostId: HostId, tabId: TabId, isStillAwaited: boolean): void => {
    if (store.requested?.id !== hostId) return
    if (!isStillAwaited || store.editing !== null) {
      arrived.set(hostId, tabId)
      return
    }
    store.dismissRequest()
    tabs.activate(tabId)
  }
}

/** The password goes straight to the service and is not kept. */
function loginOf({ id, name, address, port, user }: Host, password: string): PasswordLogin {
  return { hostId: id, label: name, address, port, user, password, size: initialSize }
}

type AttemptOutcomes = Pick<HostAttempts, 'connecting' | 'failures' | 'arrived'>

/** Connects one host to a tab and records how it went. */
function useHostDialer(service: TerminalService, outcomes: AttemptOutcomes) {
  const { connecting, failures, arrived } = outcomes
  const openTab = useOpenSessionTab(service)
  const awaitTab = useAwaitedTab()
  const showArrived = useArrivedTab(arrived)
  return async (host: Host, password: string): Promise<void> => {
    connecting.add(host.id)
    failures.delete(host.id)
    arrived.delete(host.id)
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
  const arrived = reactive(new Map<HostId, TabId>())
  const connectWith = useHostConnector(service, { connecting, failures, arrived })
  return { connecting, failures, arrived, connectWith }
}

/** The open tab announced on the requested host's prompt, and the way to it. */
function useAnnouncedSession(
  arrived: HostAttempts['arrived'],
): Pick<HostSessionState, 'connected' | 'showSession'> {
  const store = useHostStore()
  const tabs = useTabStore()
  const announced = computed(() => {
    const tabId = store.requested && arrived.get(store.requested.id)
    return tabs.tabs.find((tab) => tab.tabId === tabId)?.tabId ?? null
  })
  // By ID: editing the host must not bring the password field back.
  const forget = (_: unknown, previous?: HostId) => previous && arrived.delete(previous)
  watch(() => store.requested?.id, forget)
  return {
    connected: computed(() => announced.value !== null),
    showSession: () => {
      if (announced.value) tabs.activate(announced.value)
    },
  }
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
  return {
    ...useAnnouncedSession(attempts.arrived),
    requested,
    connecting,
    failure,
    connectWith: attempts.connectWith,
    cancel: () => store.dismissRequest(),
  }
}
