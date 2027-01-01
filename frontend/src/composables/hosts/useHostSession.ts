import { type ComputedRef, computed, reactive, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { CredentialService } from '../../services/credentials/credentialService'
import { dismissLeftQuestion } from '../../services/credentials/dismissLeftQuestion'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { Host, HostId } from '../../types/hosts/host'
import type { TabId } from '../../types/tabs/tab'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import type { LiveSession, TerminalSessionId } from '../../types/terminal/terminal'
import { useAwaitedTab } from '../tabs/useAwaitedTab'

/** The host picked in the list and how its connection is going. */
export interface HostSessionState {
  requested: ComputedRef<Host | null>
  /** Whether the requested host is connecting. */
  connecting: ComputedRef<boolean>
  /** The failure of the requested host, never of another. */
  failure: ComputedRef<CallFailure | null>
  /** Whether the requested host's session opened without showing itself. */
  connected: ComputedRef<boolean>
  showSession(): void
  /** Connects to the requested host again. */
  retry(): void
  cancel(): void
}

/** Each host's connection in flight or failed. */
interface HostAttempts {
  connecting: Set<HostId>
  failures: Map<HostId, CallFailure>
  /** Sessions opened that did not show themselves. */
  arrived: Map<HostId, TabId>
}

/**
 * Shows the new tab only if the user is still waiting for it, untouched, and
 * nothing covers it. Otherwise the panel of the host says that it is open.
 */
function useArrivedTab(arrived: HostAttempts['arrived']) {
  const store = useHostStore()
  const credentials = useCredentialStore()
  const entries = useSecretEntryStore()
  const split = useSplitStore()
  const isCovered = () => store.editing || credentials.current || entries.held
  return (hostId: HostId, tabId: TabId, isStillAwaited: boolean): void => {
    if (store.requested?.id !== hostId) return
    if (!isStillAwaited || isCovered()) {
      arrived.set(hostId, tabId)
      return
    }
    store.dismissRequest()
    split.arrive(tabId)
  }
}

/**
 * Knows whether the user is still waiting for a host. Typing its password is
 * part of asking for it, so the wait starts again with each answer.
 */
function useHostWaits() {
  const credentials = useCredentialStore()
  const awaitTab = useAwaitedTab()
  const waits = new Map<HostId, () => boolean>()
  function finish(id: HostId): boolean {
    const isStillAwaited = waits.get(id)?.() ?? false
    waits.delete(id)
    return isStillAwaited
  }
  function start(id: HostId): void {
    finish(id)
    waits.set(id, awaitTab())
  }
  // Sync: a key pressed right after the answer already counts.
  watch(
    () => credentials.lastAnswered,
    (answered) => {
      if (answered && waits.has(answered.hostId)) start(answered.hostId)
    },
    { flush: 'sync' },
  )
  return { start, finish }
}

function sessionOf(host: Host, sessionId: TerminalSessionId): LiveSession {
  const { id: hostId, name: label, address, port, user } = host
  return { sessionId, hostId, label, address, port, user, opener: 'user' }
}

/** Cancelling is what the user wanted, so it closes the panel and explains nothing. */
function useFailedAttempt(failures: HostAttempts['failures']) {
  const store = useHostStore()
  return (hostId: HostId, error: unknown): void => {
    const failure = readCallFailure(error)
    if (failure.code !== 'credentials.cancelled') failures.set(hostId, failure)
    else if (store.requested?.id === hostId) store.dismissRequest()
  }
}

/** Opens a host in a tab. Rejects with why the connection failed. */
function useHostTab(
  terminal: TerminalService,
  service: CredentialService,
): (host: Host) => Promise<TabId> {
  const tabs = useTabStore()
  return async (host) =>
    tabs.adopt(terminal, sessionOf(host, await service.openHost(host.id, initialTerminalSize)))
}

/** Connects a host and records how it went, one attempt per host at a time. */
function useHostDialer(
  openTab: (host: Host) => Promise<TabId>,
  { connecting, failures, arrived }: HostAttempts,
): (host: Host) => Promise<void> {
  const credentials = useCredentialStore()
  const waits = useHostWaits()
  const showArrived = useArrivedTab(arrived)
  const noteFailure = useFailedAttempt(failures)
  return async (host) => {
    const { id } = host
    if (connecting.has(id)) return
    connecting.add(id)
    failures.delete(id)
    arrived.delete(id)
    waits.start(id)
    try {
      showArrived(id, await openTab(host), waits.finish(id))
    } catch (error) {
      noteFailure(id, error)
    } finally {
      waits.finish(id)
      connecting.delete(id)
      credentials.returnToHost(id)
    }
  }
}

/** The open tab announced on the requested host's panel, and the way to it. */
function useAnnouncedSession(
  arrived: HostAttempts['arrived'],
): Pick<HostSessionState, 'connected' | 'showSession'> {
  const store = useHostStore()
  const tabs = useTabStore()
  const split = useSplitStore()
  const announced = computed(() => {
    const tabId = store.requested && arrived.get(store.requested.id)
    return tabs.tabs.find((tab) => tab.tabId === tabId)?.tabId ?? null
  })
  // The user closed the announced tab: there is nothing left to say.
  watch(announced, (tabId, previous) => {
    if (!tabId && previous && store.requested && arrived.delete(store.requested.id)) {
      store.dismissRequest()
    }
  })
  return {
    connected: computed(() => announced.value !== null),
    showSession: () => {
      if (announced.value) split.arrive(announced.value)
    },
  }
}

/**
 * Gives up on the question of a host the user left, or on the one it may still
 * ask: the saved password can be rejected later. The agent's are not theirs to leave.
 */
function useLeftQuestion(
  service: CredentialService,
  connecting: HostAttempts['connecting'],
): (id: HostId) => void {
  const credentials = useCredentialStore()
  return (id) => {
    if (connecting.has(id)) credentials.leaveHost(id)
    const left = credentials.questions.find(
      (question) => question.hostId === id && question.opener === 'user',
    )
    if (left) dismissLeftQuestion(service, left.questionId)
  }
}

/** Leaving a host forgets how its connection went; picking a tab leaves it. */
function useLeavingHost(attempts: HostAttempts, service: CredentialService): void {
  const store = useHostStore()
  const tabs = useTabStore()
  const dismissQuestion = useLeftQuestion(service, attempts.connecting)
  // By ID: editing the host is not leaving it.
  watch(
    () => store.requested?.id,
    (_, previous) => {
      if (!previous) return
      attempts.failures.delete(previous)
      attempts.arrived.delete(previous)
      dismissQuestion(previous)
    },
  )
  watch(
    () => tabs.selections,
    () => store.dismissRequest(),
  )
}

/** Connects on every click in the list, also on the host already requested. */
function useConnectOnRequest(connect: (host: Host) => Promise<void>): void {
  const store = useHostStore()
  const credentials = useCredentialStore()
  // An action, not a watch: clicking the same host again changes no state.
  store.$onAction(({ name, after }) => {
    if (name !== 'requestConnect') return
    after(() => {
      const host = store.requested
      if (!host) return
      credentials.returnToHost(host.id)
      credentials.showHost(host.id)
      void connect(host)
    })
  })
}

function useHostAttempts(): HostAttempts {
  return {
    connecting: reactive(new Set<HostId>()),
    failures: reactive(new Map<HostId, CallFailure>()),
    arrived: reactive(new Map<HostId, TabId>()),
  }
}

/** What is known of the attempt of the requested host. */
function useRequestedOutcome({
  connecting,
  failures,
}: HostAttempts): Pick<HostSessionState, 'requested' | 'connecting' | 'failure'> {
  const store = useHostStore()
  const requested = computed(() => store.requested)
  return {
    requested,
    connecting: computed(() => !!requested.value && connecting.has(requested.value.id)),
    failure: computed(() => (requested.value && failures.get(requested.value.id)) ?? null),
  }
}

/**
 * Connecting from the host list: a click connects with the saved password, or
 * with the one the backend asks for, and each connection gets its own tab.
 *
 * @example const { requested, failure } = useHostSession(terminalService, credentialService)
 */
export function useHostSession(
  terminal: TerminalService,
  service: CredentialService,
): HostSessionState {
  const store = useHostStore()
  const attempts = useHostAttempts()
  const connect = useHostDialer(useHostTab(terminal, service), attempts)
  useConnectOnRequest(connect)
  useLeavingHost(attempts, service)
  return {
    ...useAnnouncedSession(attempts.arrived),
    ...useRequestedOutcome(attempts),
    retry: () => {
      if (store.requested) void connect(store.requested)
    },
    cancel: () => store.dismissRequest(),
  }
}
