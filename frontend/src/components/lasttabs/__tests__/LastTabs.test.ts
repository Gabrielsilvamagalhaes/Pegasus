import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { noTabs } from '../../../services/lasttabs/__tests__/FakeLastTabsStorage'
import { lastTab } from '../../../services/lasttabs/__tests__/lastTabFixtures'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useLastTabsStore } from '../../../stores/lasttabs/useLastTabsStore'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabListStore } from '../../../stores/tabs/useTabListStore'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import type { LastTabs } from '../../../types/lasttabs/lastTab'
import { hostsOf, mountLastTabs, threeTabs } from './mountLastTabs'

enableAutoUnmount(afterEach)
beforeEach(() => {
  document.body.innerHTML = ''
})

const typedServer: LastTabs = {
  tabs: [lastTab('x', { hostId: '', label: '', directory: '/opt' })],
  splits: [],
  activeTabId: 'x',
}
const oneTab: LastTabs = { tabs: [lastTab('web')], splits: [], activeTabId: 'web' }

test('the tabs come back in their places, and only those on screen connect', async () => {
  const { credentials, rows, tabs, wrapper } = await mountLastTabs({ kept: threeTabs })
  expect(rows()).toEqual([
    ['web', 'Connecting…'],
    ['db', 'Connecting…'],
    ['ci', 'Not connected'],
  ])
  expect(tabs.activeTab?.label).toBe('db')
  expect(useSplitStore().boxes.panes.get(tabs.tabs[0]?.tabId ?? '')?.width).toBe(0.3)
  expect(credentials.lastTabs).toEqual([
    { tabId: 'tab-1', directory: '/srv', isPrivate: false },
    { tabId: 'tab-2', directory: '', isPrivate: true },
  ])
  expect(wrapper.get('[data-panel=tab-1] .message').text()).toContain('Connecting to web…')
  expect(wrapper.get('[data-panel=tab-1] .message').text()).toContain('/srv')
})

test('a connected tab is a terminal in the same place', async () => {
  const { credentials, tabs, wrapper, terminal } = await mountLastTabs({ kept: threeTabs })
  credentials.succeed('web')
  await flushPromises()
  expect(tabs.tabs[0]).toMatchObject({ tabId: 'tab-1', sessionId: 'fake-session', endReason: null })
  expect(tabs.tabs[0]?.waiting).toBeUndefined()
  expect(wrapper.find('[data-panel=tab-1] .screen').exists()).toBe(true)
  expect(tabs.splits).toHaveLength(1)
  expect(terminal.closed).toEqual([])
})

test('the others connect when the user goes to them, or all with one button', async () => {
  const kept = { ...threeTabs, tabs: [...threeTabs.tabs, lastTab('log'), lastTab('mail')] }
  const { credentials, wrapper, click } = await mountLastTabs({ kept })
  const button = () => wrapper.find('[name=connect-other-tabs]')
  expect(button().text()).toBe('Connect the other 3')
  await click('[data-tab=tab-3] [name=activate-tab]')
  expect(credentials.opened).toEqual(['web', 'db', 'ci'])
  expect(button().text()).toBe('Connect the other 2')
  await click('[name=connect-other-tabs]')
  expect(credentials.opened).toEqual(['web', 'db', 'ci', 'log', 'mail'])
  expect(button().exists()).toBe(false)
})

test('a connection that fails says why and is tried again only when asked', async () => {
  const { credentials, wrapper, click } = await mountLastTabs({ kept: threeTabs })
  credentials.fail('db', 'terminal.unreachable')
  await flushPromises()
  expect(wrapper.get('[data-panel=tab-2] [role=alert]').text()).toBe('Could not connect to db')
  expect(wrapper.get('[data-panel=tab-2] .failure').text()).toContain('The server did not answer.')
  await click('[data-tab=tab-3] [name=activate-tab]')
  await click('[data-tab=tab-2] [name=activate-tab]')
  expect(credentials.opened).toEqual(['web', 'db', 'ci'])
  await click('[data-panel=tab-2] [name=connect-waiting-tab]')
  expect(credentials.opened).toEqual(['web', 'db', 'ci', 'db'])
})

test('the user can give up on a connection', async () => {
  const { wrapper, click, rows } = await mountLastTabs({ kept: threeTabs })
  await click('[data-panel=tab-1] [name=cancel-waiting-tab]')
  expect(rows()[0]).toEqual(['web', 'Not connected'])
  expect(wrapper.get('[data-panel=tab-1] [name=connect-waiting-tab]').text()).toBe('Connect')
  // It is on screen, so it is none of the others.
  expect(wrapper.get('[name=connect-other-tabs]').text()).toBe('Connect the other one')
})

test('closing a tab gives up on its connection', async () => {
  const { credentials, tabs, click, terminal } = await mountLastTabs({ kept: threeTabs })
  await click('[data-tab=tab-1] [name=close-tab]')
  credentials.succeed('web')
  await flushPromises()
  expect(tabs.tabs.map(({ label }) => label)).toEqual(['db', 'ci'])
  expect(terminal.closed).toEqual([])
})

test('a host without a saved password asks for it inside its tab', async () => {
  const { credentials, wrapper, rows } = await mountLastTabs({ kept: threeTabs })
  credentials.ask({ hostId: 'db', label: 'db', tabId: 'tab-2' })
  await flushPromises()
  expect(rows()[1]).toEqual(['db', 'Needs the password'])
  expect(wrapper.find('.credential-layer').exists()).toBe(false)
  const input = wrapper.get<HTMLInputElement>('[data-panel=tab-2] [name=credential]')
  expect(document.activeElement).toBe(input.element)
  input.element.value = 's3cret'
  await wrapper.get('[data-panel=tab-2] form').trigger('submit')
  await flushPromises()
  expect(credentials.answers).toEqual([{ id: 'q1', secret: 's3cret', save: false }])
  expect(rows()[1]).toEqual(['db', 'Connecting…'])
})

test('a question beside the tab in front leaves the keyboard until the user goes to it', async () => {
  const { credentials, wrapper, tabs } = await mountLastTabs({ kept: threeTabs })
  credentials.ask({ hostId: 'web', label: 'web', tabId: 'tab-1' })
  await flushPromises()
  const pane = wrapper.get('[data-panel=tab-1] .waiting-pane')
  expect(pane.get('.login').attributes('inert')).toBeDefined()
  await pane.trigger('pointerdown')
  await flushPromises()
  expect(tabs.activeTabId).toBe('tab-1')
  expect(pane.get('.login').attributes('inert')).toBeUndefined()
  expect(document.activeElement).toBe(pane.get('[name=credential]').element)
})

test('a cancelled question leaves the tab not connected', async () => {
  const { credentials, click, rows } = await mountLastTabs({ kept: threeTabs })
  credentials.ask({ hostId: 'db', label: 'db', tabId: 'tab-2' })
  await flushPromises()
  await click('[data-panel=tab-2] [name=dismiss-credential]')
  expect(rows()[1]).toEqual(['db', 'Not connected'])
})

test('a server that was typed asks for its password and starts in its folder', async () => {
  const { terminal, wrapper, tabs } = await mountLastTabs({ kept: typedServer })
  expect(wrapper.get('.waiting-pane').text()).toContain('did not keep its password')
  await wrapper.get('.waiting-pane [name=credential]').setValue('s3cret')
  await wrapper.get('.waiting-pane form').trigger('submit')
  await flushPromises()
  expect(terminal.logins).toMatchObject([
    { address: 'x.example', password: 's3cret', directory: '/opt' },
  ])
  expect(tabs.tabs).toMatchObject([{ tabId: 'tab-1', sessionId: 'fake-session' }])
  expect(wrapper.find('.waiting-pane').exists()).toBe(false)
})

test('a server that was typed can wait, and says why it did not connect', async () => {
  const { terminal, wrapper, click } = await mountLastTabs({ kept: typedServer })
  const cause = { code: 'terminal.auth_rejected', detail: 'no' }
  terminal.openError = new Error('no', { cause })
  await wrapper.get('.waiting-pane [name=credential]').setValue('wrong')
  await wrapper.get('.waiting-pane form').trigger('submit')
  await flushPromises()
  expect(wrapper.find('.waiting-pane [role=alert]').exists()).toBe(true)
  await click('.waiting-pane [name=dismiss-credential]')
  expect(wrapper.find('.waiting-pane form').exists()).toBe(false)
  await click('.waiting-pane [name=connect-waiting-tab]')
  expect(wrapper.find('.waiting-pane form').exists()).toBe(true)
})

test('the tabs of a deleted host do not come back, and an edited one is as it is now', async () => {
  const hosts = hostsOf(threeTabs)
    .filter(({ id }) => id !== 'db')
    .map((host) => ({ ...host, name: `${host.name}-new` }))
  const { tabs } = await mountLastTabs({ kept: threeTabs, hosts })
  expect(tabs.tabs.map(({ label }) => label)).toEqual(['web-new', 'ci-new'])
  expect(tabs.splits).toEqual([])
  expect(tabs.activeTab?.label).toBe('ci-new')
})

test('a session that still runs gets its tab back as it is', async () => {
  const live = [liveSession('old-web', { hostId: 'web', label: 'web' })]
  const { tabs, credentials } = await mountLastTabs({ kept: threeTabs, live })
  expect(tabs.tabs.map(({ endReason }) => endReason).sort()).toEqual([
    'not_opened',
    'not_opened',
    null,
  ])
  expect(credentials.opened).toEqual(['db'])
})

test('with the option off nothing comes back and nothing is kept', async () => {
  const { tabs, storage, terminal, wrapper } = await mountLastTabs({ kept: threeTabs, isOn: false })
  expect(tabs.tabs).toEqual([])
  expect(wrapper.find('[name=server]').exists()).toBe(true)
  tabs.activate(tabs.adopt(terminal, liveSession('s1')))
  await flushPromises()
  expect(storage.kept).toEqual(noTabs)
  useLastTabsStore().choose(storage, true)
  await flushPromises()
  expect(storage.kept.tabs).toMatchObject([{ sessionId: 's1' }])
})

test('says that the tabs are back the first time alone, with the way to the setting', async () => {
  const first = await mountLastTabs({ kept: oneTab })
  expect(first.wrapper.get('.note').text()).toContain('Your tabs from last time are back.')
  await first.click('[name=change-last-tabs]')
  expect(first.wrapper.find('.note').exists()).toBe(false)
  expect(useSettingsStore()).toMatchObject({ isOpen: true, tab: 'preferences' })
  const next = await mountLastTabs({ kept: oneTab, explained: first.storage.explained })
  expect(next.wrapper.find('.note').exists()).toBe(false)
  const empty = await mountLastTabs({ kept: noTabs })
  expect([empty.storage.explained, empty.wrapper.find('.note').exists()]).toEqual([false, false])
})

test('keeps folder, privacy and order at each change, also of a session that ended', async () => {
  const { storage, tabs, credentials, terminal, click } = await mountLastTabs({ kept: threeTabs })
  const keptOf = () =>
    storage.kept.tabs.map(({ label, directory, isPrivate }) => [label, directory, isPrivate])
  const before = [
    ['web', '/srv', false],
    ['db', '', true],
    ['ci', '', false],
  ]
  expect(keptOf()).toEqual(before)
  credentials.succeed('web')
  await flushPromises()
  // The shell has not told where it is yet.
  expect(keptOf()).toEqual(before)
  useSessionDirectoryStore().note('fake-session', '/var/log')
  await flushPromises()
  terminal.end('closed', 'fake-session')
  useSessionDirectoryStore().forget('fake-session')
  await flushPromises()
  expect(keptOf()[0]).toEqual(['web', '/var/log', false])
  expect(storage.kept.splits).toEqual([{ way: 'row', share: 0.3, first: 'tab-1', second: 'tab-2' }])
  tabs.adopt(terminal, liveSession('agents', { opener: 'agent' }))
  const program = { kind: 'docker-shell', name: 'redis' } as const
  tabs.activate(tabs.adopt(terminal, liveSession('docker', { program })))
  await click('[data-tab=tab-3] [name=close-tab]')
  expect(storage.kept.tabs.map(({ label }) => label)).toEqual(['web', 'db'])
  expect(storage.kept.activeTabId).toBe('tab-2')
})

test('names and the order of the list come back, and a name survives the connection', async () => {
  const [web, db, ci] = [
    lastTab('web', { customName: 'Checkout errors' }),
    lastTab('db'),
    lastTab('ci'),
  ]
  const kept = { tabs: [web, db, ci], splits: [], activeTabId: 'web' }
  const { credentials, rows, storage, tabs } = await mountLastTabs({ kept })
  expect(rows()[0]).toEqual(['Checkout errors', 'web Connecting…'])
  credentials.succeed('web')
  await flushPromises()
  expect(rows()[0]?.[0]).toBe('Checkout errors')
  tabs.rename('tab-3', 'Nightly')
  useTabListStore().moveTo('tab-3', 0)
  await flushPromises()
  expect(storage.kept.tabs.map(({ label, customName }) => [label, customName])).toEqual([
    ['ci', 'Nightly'],
    ['web', 'Checkout errors'],
    ['db', undefined],
  ])
})
