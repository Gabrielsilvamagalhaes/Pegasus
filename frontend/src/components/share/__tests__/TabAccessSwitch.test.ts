import { flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { pressDown, typeKeys } from '../../secretentry/__tests__/windowKeyboard'
import { type MountedSharing, mountSharing, pressMouseOn, useMyTerminal } from './mountSharing'

const access = '[name=tab-access]'

afterEach(() => {
  document.body.innerHTML = ''
})

const isOn = ({ wrapper }: MountedSharing) => wrapper.get(access).attributes('aria-checked')

/** What the banner over the terminal of `mine` says, or nothing. */
function noteOver({ wrapper }: MountedSharing): string {
  const banner = wrapper.findAll('[data-panel]')[2]?.find('.terminal-banner')
  return banner?.exists() ? banner.text() : ''
}

test('a tab is open to the agent until the user keeps it to themself', async () => {
  const mounted = await mountSharing()
  expect(mounted.wrapper.findAll(access)).toHaveLength(1)
  expect(mounted.wrapper.get(access).text()).toBe('Agent can use this tab')
  expect(isOn(mounted)).toBe('true')
  expect(noteOver(mounted)).toBe('')
  await mounted.click(access)
  expect(mounted.sharing.choices).toEqual(['private mine'])
  expect(isOn(mounted)).toBe('false')
  expect(noteOver(mounted)).toBe('Only you use this tab. The agent cannot read it or type in it.')
  await mounted.click(access)
  expect(mounted.sharing.choices).toEqual(['private mine', 'open mine'])
  expect(noteOver(mounted)).toBe('')
})

test('says so over a terminal beside the one in front, which nobody went to yet', async () => {
  const sharing = new FakeShareService({ other: 'private' })
  const { wrapper, tabs, mine } = await mountSharing({ sharing })
  const other = tabs.tabs[0]?.tabId ?? ''
  expect(wrapper.get(`[data-panel=${other}]`).text()).not.toContain('Only you use this tab.')
  tabs.splits = [{ way: 'row', share: 0.5, first: other, second: mine }]
  await flushPromises()
  expect(wrapper.get(`[data-panel=${other}]`).text()).toContain('Only you use this tab.')
})

test('the agent that works in the tab leaves with the switch', async () => {
  const takeover = new FakeTakeoverService([userControl({ sessionId: 'mine' })])
  const mounted = await mountSharing({ takeover })
  expect(noteOver(mounted)).toContain('You type here.')
  await mounted.click(access)
  takeover.change(userControl({ sessionId: 'mine', agentGone: true }))
  await flushPromises()
  expect(mounted.wrapper.findAll('[data-panel]')[2]?.findAll('.terminal-banner')).toHaveLength(1)
  expect(noteOver(mounted)).toContain('Only you use this tab.')
})

test('offers no switch where no agent gets in, nor in its own tab or one that ended', async () => {
  const sharing = new FakeShareService({ other: 'out_of_reach' })
  const { wrapper, tabs, terminal, mine } = await mountSharing({ sharing })
  for (const tab of tabs.tabs.filter(({ tabId }) => tabId !== mine)) {
    tabs.activate(tab.tabId)
    await flushPromises()
    expect(wrapper.find(`[data-panel=${tab.tabId}]`).find(access).exists()).toBe(false)
  }
  tabs.activate(mine)
  terminal.end('exited', 'mine')
  await flushPromises()
  expect(wrapper.find(access).exists()).toBe(false)
})

test('a tab that reconnects is asked about again', async () => {
  const sharing = new FakeShareService({ mine: 'private', again: 'open' })
  const mounted = await mountSharing({ sharing })
  expect(isOn(mounted)).toBe('false')
  mounted.terminal.end('connection_lost', 'mine')
  mounted.tabs.replaceSession(mounted.terminal, mounted.mine, liveSession('again'))
  await flushPromises()
  expect(isOn(mounted)).toBe('true')
})

test('a choice that failed is told, and the switch stays', async () => {
  const mounted = await mountSharing()
  mounted.sharing.error = new Error('x', { cause: { code: 'share.session_over', detail: 'x' } })
  await mounted.click(access)
  expect(mounted.wrapper.get('.bar [role=alert]').text()).toContain('already ended')
  expect(isOn(mounted)).toBe('true')
})

test('a click leaves the keyboard to the terminal, and no key switches it', async () => {
  const mounted = await mountSharing()
  const input = useMyTerminal(mounted)
  await pressMouseOn(mounted, access)
  expect(document.activeElement).toBe(input)
  await typeKeys('y \n')
  expect(mounted.terminal.typed.join('')).toBe('y \r')
  input.blur()
  for (const key of ['Enter', ' ', 'y', 'Escape']) await pressDown(key)
  expect(mounted.sharing.choices).toEqual(['private mine'])
})

test('the backend knows which tab is on screen', async () => {
  const { sharing, tabs } = await mountSharing()
  expect(sharing.shown.at(-1)).toBe('mine')
  tabs.showNewConnection()
  await flushPromises()
  expect(sharing.shown.at(-1)).toBeNull()
})
