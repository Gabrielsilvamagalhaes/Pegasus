import { type InjectionKey, onScopeDispose, watch } from 'vue'
import type { NetworkStatus } from '../../services/reconnect/networkStatus'
import type { ReconnectService } from '../../services/reconnect/reconnectService'
import { ServerWaits } from '../../services/reconnect/serverWaits'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useAutoReconnectStore } from '../../stores/reconnect/useAutoReconnectStore'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab, TabId } from '../../types/tabs/tab'
import { type LoginOutcome, type LostTabLogin, useLostTabLogin } from './useLostTabLogin'
import { type LostTabs, serverOf, useLostTabs } from './useLostTabs'

/** What the user can do about a lost connection. Each is about one tab. */
export interface AutoReconnect {
  tryNow(tabId: TabId): void
  stop(tabId: TabId): void
  /** Starts again after Pegasus gave up or the user stopped it. */
  reconnect(tabId: TabId): Promise<void>
  /** Logs in with what the user typed, which is not kept. */
  sendSecret(tabId: TabId, secret: string): Promise<void>
}

/** What it takes to connect. */
export interface ReconnectSurroundings {
  terminal: TerminalService
  reconnects: ReconnectService
  network: NetworkStatus
}

const tickInterval = 1000

/** Between two ticks this long the computer was asleep: no timer runs then. */
const sleepGap = 60_000

/** The parts that the actions share. */
interface ReconnectLoop {
  waits: ServerWaits
  lostTabs: LostTabs
  login: LostTabLogin
  /** Tries whatever is due, and shows when the rest is. */
  run(): void
}

/** Shows when each tab is tried next. */
function usePublishing(waits: ServerWaits, lostTabs: LostTabs): () => void {
  const store = useLostTabStore()
  return () => {
    const now = Date.now()
    store.now = now
    store.nextTries = Object.fromEntries(
      lostTabs.trying().map((tab) => [tab.tabId, waits.nextTry(serverOf(tab), now)]),
    )
    waits.keepOnly(new Set(lostTabs.trying().map(serverOf)))
  }
}

function useLoop({ terminal, reconnects }: ReconnectSurroundings): ReconnectLoop {
  const store = useLostTabStore()
  const waits = new ServerWaits()
  const lostTabs = useLostTabs(waits)
  const login = useLostTabLogin(terminal, reconnects)
  const publish = usePublishing(waits, lostTabs)
  let isOver = false
  onScopeDispose(() => {
    isOver = true
  })
  function settle(server: string, tab: SessionTab, outcome: LoginOutcome): void {
    if (outcome.kind === 'unreachable') waits.noteSilence(server, Date.now(), store.isOnline)
    else waits.noteAnswer(server, Date.now())
    if (outcome.kind !== 'unreachable' && outcome.kind !== 'connected') {
      lostTabs.noteFailure(tab, outcome)
    }
  }
  /** One tab at a time: many logins at once look like an attack to a server. */
  async function tryServer(server: string): Promise<void> {
    const [tab] = lostTabs.trying(server)
    if (!tab) return
    waits.noteAsking(server)
    settle(server, tab, await login(tab, 'saved'))
    lostTabs.follow()
    run()
  }
  function run(): void {
    if (isOver) return
    publish()
    const due = waits.due(Date.now())
    for (const server of due) void tryServer(server)
  }
  return { waits, lostTabs, login, run }
}

/** Runs while a tab is trying, and only then. */
function useTicking({ waits, lostTabs, run }: ReconnectLoop): () => void {
  const store = useLostTabStore()
  let timer: ReturnType<typeof setInterval> | undefined
  let last = 0
  function tick(): void {
    const elapsed = Date.now() - last
    last = Date.now()
    if (elapsed > sleepGap) waits.beginAll(last)
    else if (store.isOnline) {
      const silent = new Set(waits.spendPatience(elapsed))
      for (const tab of lostTabs.trying()) {
        if (silent.has(serverOf(tab))) lostTabs.change(tab.tabId, { phase: 'silent' })
      }
    }
    run()
  }
  function stop(): void {
    clearInterval(timer)
    timer = undefined
  }
  onScopeDispose(stop)
  return () => {
    if (!lostTabs.trying().length) return stop()
    if (timer !== undefined) return
    last = Date.now()
    timer = setInterval(tick, tickInterval)
  }
}

function useNetworkNews(network: NetworkStatus, { waits, run }: ReconnectLoop): void {
  const store = useLostTabStore()
  store.isOnline = network.isOnline()
  const stopListening = network.onChange((isOnline) => {
    store.isOnline = isOnline
    if (isOnline) waits.beginAll(Date.now())
    else waits.holdAll(Date.now())
    run()
  })
  onScopeDispose(stopListening)
}

/** The ways on that the user has. */
function actionsOf({ waits, lostTabs, login, run }: ReconnectLoop): AutoReconnect {
  function tryFrom(tab: SessionTab): void {
    lostTabs.change(tab.tabId, { phase: 'trying', failure: null, isSending: false })
    waits.begin(serverOf(tab), Date.now())
    run()
  }
  async function askAndConnect(tab: SessionTab): Promise<void> {
    lostTabs.change(tab.tabId, { phase: 'connecting', failure: null })
    const outcome = await login(tab, 'ask')
    if (outcome.kind === 'unreachable') tryFrom(tab)
    else if (outcome.kind !== 'connected') lostTabs.noteFailure(tab, outcome)
    run()
  }
  /** Returns whether the same secret may be good for another tab. */
  async function sendFor(tab: SessionTab, secret: string): Promise<boolean> {
    lostTabs.change(tab.tabId, { isSending: true, failure: null })
    const outcome = await login(tab, { secret })
    lostTabs.change(tab.tabId, { isSending: false })
    if (outcome.kind === 'unreachable') tryFrom(tab)
    if (outcome.kind === 'refused') lostTabs.change(tab.tabId, { failure: outcome.failure })
    return outcome.kind === 'connected'
  }
  return {
    tryNow: (tabId) => {
      const found = lostTabs.find(tabId)
      if (found) tryFrom(found.tab)
    },
    stop: (tabId) => {
      lostTabs.change(tabId, { phase: 'stopped', failure: null })
      run()
    },
    reconnect: async (tabId) => {
      const found = lostTabs.find(tabId)
      if (!found) return
      // The saved password would be refused again, so the user is asked for another.
      const needsUser = found.lost.phase === 'refused' && found.tab.hostId !== ''
      if (needsUser) await askAndConnect(found.tab)
      else tryFrom(found.tab)
    },
    sendSecret: async (tabId, secret) => {
      const found = lostTabs.find(tabId)
      if (!found) return
      for (const tab of lostTabs.withLoginOf(found.tab, 'password')) {
        if (!(await sendFor(tab, secret))) return
      }
    },
  }
}

/**
 * Connects the tabs again whose connection was lost, as long as the user wants it. It tries
 * when the network is back, and then from time to time. Nothing that ran is started again,
 * and the tab on screen stays the same. Call it once for the window.
 *
 * @example provide(autoReconnectKey, useAutoReconnect({ terminal, reconnects, network }))
 */
export function useAutoReconnect(surroundings: ReconnectSurroundings): AutoReconnect {
  const tabs = useTabStore()
  const choice = useAutoReconnectStore()
  const store = useLostTabStore()
  const loop = useLoop(surroundings)
  useNetworkNews(surroundings.network, loop)
  const keepTicking = useTicking(loop)
  watch(
    () => [tabs.tabs, choice.isOn],
    () => {
      loop.lostTabs.follow()
      loop.run()
    },
    { immediate: true },
  )
  watch(() => Object.values(store.lost).map(({ phase }) => phase), keepTicking, { immediate: true })
  return actionsOf(loop)
}

/**
 * Injects what the user can do about a lost connection.
 *
 * @example const { stop } = injectRequired(autoReconnectKey)
 */
export const autoReconnectKey: InjectionKey<AutoReconnect> = Symbol('AutoReconnect')
