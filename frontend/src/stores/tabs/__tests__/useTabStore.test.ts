import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { lastTab } from '../../../services/lasttabs/__tests__/lastTabFixtures'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../useTabStore'

beforeEach(() => setActivePinia(createPinia()))

function twoTabs() {
  const service = new FakeTerminalService()
  const tabs = useTabStore()
  const first = tabs.adopt(service, liveSession('a'))
  const second = tabs.adopt(service, liveSession('b'))
  return { service, tabs, first, second }
}

test('gives each session one tab and shows none by itself', () => {
  const { service, tabs, first, second } = twoTabs()
  expect(tabs.adopt(service, liveSession('a'))).toBe(first)
  expect(tabs.tabs.map((tab) => tab.tabId)).toEqual([first, second])
  expect(tabs.activeTab).toBeNull()
})

test('a name of the user stays through a new session, and an empty one takes it away', () => {
  const { service, tabs, first } = twoTabs()
  tabs.rename(first, '  Logs ')
  tabs.replaceSession(service, first, liveSession('c'))
  expect(tabs.tabs.map(({ customName }) => customName)).toEqual(['Logs', undefined])
  tabs.rename(first, ' ')
  expect(tabs.tabs[0]?.customName).toBeUndefined()
})

test('the neighbour of a closed tab is the one beside it in the list', async () => {
  const { service, tabs, first, second } = twoTabs()
  const third = tabs.adopt(service, liveSession('c'))
  tabs.order = [third, first, second]
  tabs.activate(third)
  await tabs.close(service, third)
  expect([tabs.activeTabId, tabs.order]).toEqual([first, [first, second]])
})

test('records why each session ended', () => {
  const { service, tabs } = twoTabs()
  service.end('exited', 'b')
  expect(tabs.tabs.map((tab) => tab.endReason)).toEqual([null, 'exited'])
})

test('closing a tab ends its session and shows the neighbour', async () => {
  const { service, tabs, first, second } = twoTabs()
  tabs.activate(second)
  const selections = tabs.selections
  await tabs.close(service, second)
  expect(service.closed).toEqual(['b'])
  expect(tabs.activeTabId).toBe(first)
  expect(tabs.selections).toBe(selections)
  await tabs.close(service, first)
  await tabs.close(service, 'gone')
  expect(tabs.activeTabId).toBeNull()
  expect(service.closed).toEqual(['b', 'a'])
})

test('withdrawing the tab on screen shows no other tab in its place', () => {
  const { service, tabs, first, second } = twoTabs()
  tabs.activate(second)
  tabs.withdraw(second)
  expect(tabs.tabs.map((tab) => tab.tabId)).toEqual([first])
  expect(tabs.activeTabId).toBeNull()
  expect(service.closed).toEqual([])
})

test('withdrawing a hidden tab leaves the one on screen', () => {
  const { tabs, first, second } = twoTabs()
  tabs.activate(first)
  tabs.withdraw(second)
  tabs.withdraw('gone')
  expect(tabs.tabs.map((tab) => tab.tabId)).toEqual([first])
  expect(tabs.activeTabId).toBe(first)
})

test('a tab takes a new session and stays the same tab', () => {
  const { service, tabs, first, second } = twoTabs()
  service.end('connection_lost', 'a')
  tabs.activate(second)
  tabs.replaceSession(service, first, liveSession('b'))
  expect(tabs.tabs).toMatchObject([{ tabId: first, sessionId: 'b', endReason: null }])
  expect(tabs.activeTabId).toBe(first)
  expect(service.closed).toEqual(['a'])
  service.end('exited', 'b')
  expect(tabs.tabs[0]?.endReason).toBe('exited')
})

test('showing the connection form leaves every tab open', () => {
  const { tabs, first } = twoTabs()
  tabs.activate(first)
  tabs.showNewConnection()
  expect(tabs.activeTab).toBeNull()
  expect(tabs.tabs).toHaveLength(2)
})

test('a tab that came back by itself keeps its terminal and its place', () => {
  const { service, tabs, first, second } = twoTabs()
  tabs.activate(second)
  tabs.replaceSession(service, first, liveSession('c'), { lostAt: 1, backAt: 2 })
  tabs.replaceSession(service, first, liveSession('d'), { lostAt: 3, backAt: 4 })
  expect(tabs.activeTabId).toBe(second)
  const resumed = { drawnFor: 'a', lostAt: 3, backAt: 4 }
  expect(tabs.tabs.find((tab) => tab.tabId === first)).toMatchObject({ sessionId: 'd', resumed })
  tabs.replaceSession(service, first, liveSession('e'))
  expect(tabs.tabs.find((tab) => tab.tabId === first)?.resumed).toBeUndefined()
})

test('closing a tab of a split shows the one that takes its room', async () => {
  const { service, tabs, first, second } = twoTabs()
  const third = tabs.adopt(service, liveSession('c'))
  tabs.splits = [{ way: 'row', share: 0.5, first, second: third }]
  tabs.activate(third)
  await tabs.close(service, third)
  // The list has another tab after it, and the split is what the user looks at.
  expect(tabs.activeTabId).toBe(first)
  expect(tabs.splits).toEqual([])
  expect(tabs.tabs.map((tab) => tab.tabId)).toEqual([first, second])
})

test('withdrawing a tab of a split gives the keyboard to no other (issue #12)', () => {
  const { tabs, first, second } = twoTabs()
  tabs.splits = [{ way: 'row', share: 0.5, first, second }]
  tabs.activate(second)
  tabs.withdraw(second)
  expect(tabs.activeTabId).toBeNull()
  expect(tabs.splits).toEqual([])
})

test('a tab of the last time has no session to end, closed or connected', async () => {
  const { service, tabs } = twoTabs()
  const waiting = tabs.addWaiting(lastTab('x', { directory: '/srv', isPrivate: true }))
  const closed = tabs.addWaiting(lastTab('y'))
  expect(tabs.tabs[2]).toMatchObject({
    endReason: 'not_opened',
    waiting: { directory: '/srv', isPrivate: true },
  })
  tabs.replaceSession(service, waiting, liveSession('c'))
  await tabs.close(service, closed)
  expect(tabs.tabs[2]).toEqual({ ...liveSession('c'), tabId: waiting, endReason: null })
  expect(service.closed).toEqual([])
})
