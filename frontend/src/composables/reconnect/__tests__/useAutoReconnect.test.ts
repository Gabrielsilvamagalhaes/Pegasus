import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { type EffectScope, effectScope } from 'vue'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { FakeAutoReconnectStorage } from '../../../services/reconnect/__tests__/FakeAutoReconnectStorage'
import { FakeNetworkStatus } from '../../../services/reconnect/__tests__/FakeNetworkStatus'
import { FakeReconnectService } from '../../../services/reconnect/__tests__/FakeReconnectService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useAutoReconnectStore } from '../../../stores/reconnect/useAutoReconnectStore'
import { useLostTabStore } from '../../../stores/reconnect/useLostTabStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import type { LiveSession } from '../../../types/terminal/terminal'
import { useAutoReconnect } from '../useAutoReconnect'

const unreachable = codedError('terminal.unreachable')
const needed = codedError('reconnect.credential_needed')
const refused = codedError('terminal.auth_rejected')

let scope: EffectScope

/** A window over fakes that takes care of its lost connections. */
function reconnectFixture() {
  const terminal = new FakeTerminalService()
  const reconnects = new FakeReconnectService()
  const network = new FakeNetworkStatus()
  const storage = new FakeAutoReconnectStorage()
  useAutoReconnectStore().load(storage)
  const tabs = useTabStore()
  const losses = useLostTabStore()
  const open = (id: string, over: Partial<LiveSession> = {}) =>
    tabs.adopt(terminal, liveSession(id, { hostId: 'a', label: 'web-1', ...over }))
  const actions = scope.run(() => useAutoReconnect({ terminal, reconnects, network }))
  if (!actions) throw new Error('invalid scope: stopped; expected one that runs')
  const lose = async (...ids: string[]) => {
    for (const id of ids) terminal.end('connection_lost', id)
    await flushPromises()
  }
  const pass = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000)
    await flushPromises()
  }
  const sessionOf = (tabId: string) => tabs.tabs.find((tab) => tab.tabId === tabId)?.sessionId
  return {
    terminal,
    reconnects,
    network,
    storage,
    tabs,
    losses,
    open,
    actions,
    lose,
    pass,
    sessionOf,
  }
}

describe('useAutoReconnect', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(1_000_000)
    setActivePinia(createPinia())
    scope = effectScope()
  })
  afterEach(() => {
    scope.stop()
    vi.useRealTimers()
  })

  it('puts a new session in the same tab and folder, and keeps its terminal', async () => {
    const { reconnects, tabs, losses, open, lose } = reconnectFixture()
    const tabId = open('old')
    useSessionDirectoryStore().note('old', '/srv/app')
    await lose('old')
    expect(reconnects.calls).toMatchObject([
      { way: 'saved', target: 'a', lost: { sessionId: 'old', directory: '/srv/app' } },
    ])
    expect(tabs.tabs).toMatchObject([
      {
        tabId,
        sessionId: 'new-1',
        endReason: null,
        resumed: { drawnFor: 'old', lostAt: 1_000_000 },
      },
    ])
    expect(losses.shownOf(tabId)).toBeNull()
    await lose('new-1')
    expect(tabs.tabs[0]?.resumed?.drawnFor).toBe('old')
  })

  it('tries after 2, 5, 10 and 20 seconds and then every 30', async () => {
    const { reconnects, losses, open, lose, pass } = reconnectFixture()
    reconnects.error = unreachable
    const tabId = open('old')
    await lose('old')
    expect([losses.shownOf(tabId), losses.secondsLeft(tabId)]).toEqual(['waiting', 2])
    for (const [seconds, tries] of [
      [1, 1],
      [1, 2],
      [5, 3],
      [10, 4],
      [20, 5],
      [29, 5],
      [1, 6],
    ] as const) {
      await pass(seconds)
      expect(reconnects.calls).toHaveLength(tries)
    }
  })

  it('gives up after 30 minutes, until the user asks', async () => {
    const { reconnects, losses, open, lose, pass, actions, sessionOf } = reconnectFixture()
    reconnects.error = unreachable
    const tabId = open('old')
    await lose('old')
    await pass(30 * 60 + 1)
    expect(losses.shownOf(tabId)).toBe('silent')
    const tries = reconnects.calls.length
    await pass(120)
    expect(reconnects.calls).toHaveLength(tries)
    reconnects.error = null
    await actions.reconnect(tabId)
    await flushPromises()
    expect(sessionOf(tabId)).toBe('new-1')
  })

  it('waits for the network, for however long, and then connects at once', async () => {
    const { reconnects, network, losses, open, lose, pass, sessionOf } = reconnectFixture()
    const tabId = open('old')
    network.turn(false)
    reconnects.error = unreachable
    await lose('old')
    expect(losses.shownOf(tabId)).toBe('offline')
    await pass(2 * 60 * 60)
    expect(losses.shownOf(tabId)).toBe('offline')
    reconnects.error = null
    network.turn(true)
    await flushPromises()
    expect(sessionOf(tabId)).toBe('new-1')
  })

  it('tries at once when the computer wakes up', async () => {
    const { reconnects, open, lose, pass, sessionOf } = reconnectFixture()
    reconnects.error = unreachable
    const tabId = open('old')
    await lose('old')
    await pass(20)
    vi.setSystemTime(Date.now() + 8 * 60 * 60_000)
    reconnects.error = null
    await pass(1)
    expect(sessionOf(tabId)).toBe('new-1')
  })

  it('connects the tabs of one server one after the other, the one on screen first', async () => {
    const { reconnects, tabs, losses, open, lose } = reconnectFixture()
    const [first, second] = [open('one'), open('two')]
    tabs.activate(second)
    reconnects.hold()
    await lose('one', 'two')
    expect(reconnects.calls.map(({ lost }) => lost?.sessionId)).toEqual(['two'])
    expect(losses.shownOf(first)).toBe('connecting')
    reconnects.release()
    await flushPromises()
    expect(reconnects.calls.map(({ lost }) => lost?.sessionId)).toEqual(['two', 'one'])
    expect(tabs.activeTabId).toBe(second)
  })

  it('asks a silent server once for all its tabs', async () => {
    const { reconnects, losses, open, lose } = reconnectFixture()
    reconnects.error = unreachable
    const both = [open('one'), open('two', { user: 'root', hostId: 'b' })]
    await lose('one', 'two')
    expect(reconnects.calls).toHaveLength(1)
    expect(both.map(losses.shownOf)).toEqual(['waiting', 'waiting'])
  })

  it('offers a refused password once, and then asks the user', async () => {
    const { reconnects, losses, open, lose, pass, actions, sessionOf } = reconnectFixture()
    reconnects.failures = [refused]
    const both = [open('one'), open('two')]
    await lose('one', 'two')
    await pass(600)
    expect(reconnects.calls).toHaveLength(1)
    expect(both.map(losses.shownOf)).toEqual(['refused', 'refused'])
    await actions.reconnect(both[0] as string)
    expect(reconnects.calls.at(-1)).toMatchObject({ way: 'ask', target: 'a' })
    expect(sessionOf(both[0] as string)).toBe('new-1')
  })

  it('logs in every tab with the password that the user typed once', async () => {
    const { reconnects, losses, open, lose, actions } = reconnectFixture()
    reconnects.failures = [needed, refused]
    const both = [open('one'), open('two')]
    await lose('one', 'two')
    expect(both.map(losses.shownOf)).toEqual(['password', 'password'])
    await actions.sendSecret(both[0] as string, 'typo')
    expect(losses.lost[both[0] as string]).toMatchObject({
      phase: 'password',
      failure: { code: 'terminal.auth_rejected' },
      isSending: false,
    })
    await actions.sendSecret(both[0] as string, 'right')
    expect(both.map(losses.shownOf)).toEqual([null, null])
    expect(reconnects.secrets).toEqual(['typo', 'right', 'right'])
    expect(JSON.stringify(losses.$state)).not.toContain('right')
  })

  it('asks for the password of a server that is not saved once that answers', async () => {
    const { reconnects, losses, open, lose, pass, actions, sessionOf } = reconnectFixture()
    reconnects.failures = [unreachable]
    const tabId = open('old', { hostId: '', label: '' })
    await lose('old')
    expect(losses.shownOf(tabId)).toBe('waiting')
    await pass(2)
    expect(losses.shownOf(tabId)).toBe('password')
    await actions.sendSecret(tabId, 's3cret')
    expect(reconnects.calls.map(({ way }) => way)).toEqual(['check', 'check', 'typed'])
    expect(sessionOf(tabId)).toBe('new-1')
  })

  it('goes back to trying when the server leaves before the password arrives', async () => {
    const { reconnects, losses, open, lose, actions } = reconnectFixture()
    reconnects.failures = [needed, unreachable, unreachable]
    const tabId = open('old')
    await lose('old')
    await actions.sendSecret(tabId, 's3cret')
    await flushPromises()
    expect(losses.shownOf(tabId)).toBe('waiting')
  })

  it('leaves nothing open when the user stops a try or closes the tab', async () => {
    const { terminal, reconnects, tabs, losses, open, lose, pass, actions } = reconnectFixture()
    const [stopped, closed] = [open('one'), open('two', { address: '10.0.0.2' })]
    reconnects.hold()
    await lose('one', 'two')
    actions.stop(stopped)
    await tabs.close(terminal, closed)
    reconnects.release()
    await flushPromises()
    await pass(60)
    expect(losses.shownOf(stopped)).toBe('stopped')
    expect(terminal.closed).toEqual(expect.arrayContaining(['new-1', 'new-2']))
    expect(tabs.tabs).toMatchObject([{ tabId: stopped, sessionId: 'one' }])
    expect(reconnects.calls).toHaveLength(2)
  })

  it('tries at once when the user says so', async () => {
    const { reconnects, open, lose, pass, actions, sessionOf } = reconnectFixture()
    reconnects.failures = [unreachable, unreachable, unreachable]
    const tabId = open('old')
    await lose('old')
    await pass(8)
    actions.tryNow(tabId)
    await flushPromises()
    expect(sessionOf(tabId)).toBe('new-1')
  })

  it.each([
    ['an exit', {}, 'exited'],
    ['a Disconnect', {}, 'closed'],
    ['a tab of the agent', { opener: 'agent' }, 'connection_lost'],
    [
      'a shell of a container',
      { program: { kind: 'docker-shell', name: 'db' } },
      'connection_lost',
    ],
  ] as const)('leaves %s alone', async (_, over, reason) => {
    const { terminal, reconnects, losses, open } = reconnectFixture()
    const tabId = open('old', over)
    terminal.end(reason, 'old')
    await flushPromises()
    expect(reconnects.calls).toEqual([])
    expect(losses.shownOf(tabId)).toBeNull()
  })

  it('stops when the user turns it off, and takes the lost tabs up when it is on again', async () => {
    const { reconnects, storage, losses, open, lose, pass, sessionOf } = reconnectFixture()
    reconnects.error = unreachable
    const tabId = open('old')
    await lose('old')
    useAutoReconnectStore().change(storage, false)
    await pass(60)
    expect(reconnects.calls).toHaveLength(1)
    expect(losses.shownOf(tabId)).toBeNull()
    reconnects.error = null
    useAutoReconnectStore().change(storage, true)
    await flushPromises()
    expect(sessionOf(tabId)).toBe('new-1')
  })

  it('runs no timer while nothing is lost', async () => {
    const { reconnects, open, lose, pass } = reconnectFixture()
    reconnects.failures = [unreachable]
    open('old')
    expect(vi.getTimerCount()).toBe(0)
    await lose('old')
    expect(vi.getTimerCount()).toBe(1)
    await pass(3)
    expect(vi.getTimerCount()).toBe(0)
  })
})
