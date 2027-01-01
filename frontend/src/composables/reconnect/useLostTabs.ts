import type { FailedLogin } from '../../services/reconnect/loginOutcome'
import type { ServerWaits } from '../../services/reconnect/serverWaits'
import { useAutoReconnectStore } from '../../stores/reconnect/useAutoReconnectStore'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import { useReconnectStore } from '../../stores/reconnect/useReconnectStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { LostTab } from '../../types/reconnect/lostTab'
import type { SessionTab, TabId } from '../../types/tabs/tab'

/** The server of a tab. All who lost it wait together. */
export const serverOf = ({ address, port }: SessionTab): string => `${address}:${port}`

/** Who the tab logs in as. What the server says to one goes for all with the same. */
const loginOf = (tab: SessionTab): string => `${tab.hostId} ${tab.user} ${serverOf(tab)}`

/** The tabs with a lost connection, and what they are up to. */
export interface LostTabs {
  /** Brings the list up to date with the tabs that are open. */
  follow(): void
  find(tabId: TabId): { tab: SessionTab; lost: LostTab } | null
  /** Those that try by themselves, the one on screen first. */
  trying(server?: string): SessionTab[]
  /** Those in `phase` that log in as the tab does, which comes first. */
  withLoginOf(tab: SessionTab, phase: LostTab['phase']): SessionTab[]
  change(tabId: TabId, changes: Partial<LostTab>): void
  /** Notes that trying again cannot help, for all that would hear the same. */
  noteFailure(tab: SessionTab, outcome: Exclude<FailedLogin, { kind: 'unreachable' }>): void
}

/**
 * Only what the user opened, and only a login shell: a program would not go on where it
 * was. An exit and a Disconnect were asked for.
 */
function isCaredFor({ endReason, opener, program }: SessionTab): boolean {
  return endReason === 'connection_lost' && opener === 'user' && !program
}

function newLoss({ tabId, sessionId }: SessionTab): LostTab {
  return {
    tabId,
    sessionId,
    lostAt: Date.now(),
    phase: 'trying',
    failure: null,
    secretKind: 'password',
    isSending: false,
  }
}

function phaseAfter(outcome: Parameters<LostTabs['noteFailure']>[1]): Partial<LostTab> {
  if (outcome.kind === 'cancelled') return { phase: 'stopped' }
  if (outcome.kind === 'refused') return { phase: 'refused', failure: outcome.failure }
  return { phase: 'password', secretKind: outcome.secretKind, failure: null }
}

function useFollowing(waits: ServerWaits): () => void {
  const tabs = useTabStore()
  const { lost } = useLostTabStore()
  const choice = useAutoReconnectStore()
  const byHand = useReconnectStore()
  const isLost = (tab: SessionTab) => choice.isOn && isCaredFor(tab)
  return () => {
    for (const { tabId, sessionId } of Object.values(lost)) {
      const tab = tabs.tabs.find((open) => open.tabId === tabId)
      if (!tab || tab.sessionId !== sessionId || !isLost(tab)) delete lost[tabId]
    }
    for (const tab of tabs.tabs.filter(isLost)) {
      if (lost[tab.tabId] || byHand.attempts.get(tab.tabId)?.connecting) continue
      lost[tab.tabId] = newLoss(tab)
      waits.begin(serverOf(tab), Date.now())
    }
  }
}

/**
 * Keeps the list of the tabs that lost their connection. `waits` is told of each server.
 *
 * @example const lostTabs = useLostTabs(waits); lostTabs.follow()
 */
export function useLostTabs(waits: ServerWaits): LostTabs {
  const tabs = useTabStore()
  const { lost } = useLostTabStore()
  const inPhase = (phase: LostTab['phase']) =>
    tabs.tabs
      .filter(({ tabId }) => lost[tabId]?.phase === phase)
      .sort((a, b) => Number(b.tabId === tabs.activeTabId) - Number(a.tabId === tabs.activeTabId))
  const change = (tabId: TabId, changes: Partial<LostTab>) => {
    const known = lost[tabId]
    if (known) Object.assign(known, changes)
  }
  const withLoginOf = (tab: SessionTab, phase: LostTab['phase']) => {
    const others = inPhase(phase).filter((other) => other.tabId !== tab.tabId)
    return [tab, ...others.filter((other) => loginOf(other) === loginOf(tab))]
  }
  return {
    follow: useFollowing(waits),
    find: (tabId) => {
      const tab = tabs.tabs.find((open) => open.tabId === tabId)
      const known = lost[tabId]
      return tab && known ? { tab, lost: known } : null
    },
    trying: (server) =>
      inPhase('trying').filter((tab) => server === undefined || serverOf(tab) === server),
    withLoginOf,
    change,
    noteFailure: (tab, outcome) => {
      for (const { tabId } of withLoginOf(tab, 'trying')) change(tabId, phaseAfter(outcome))
    },
  }
}
