import { flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { FakeShareService, shareAgent } from '../../../services/share/__tests__/FakeShareService'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { pressDown, typeKeys } from '../../secretentry/__tests__/windowKeyboard'
import { type MountedSharing, mountSharing, pressMouseOn, useMyTerminal } from './mountSharing'

const offer = '[name=share-tab]'
const confirm = '[name=confirm-share]'
const stop = '[name=stop-sharing]'
const handOver = '[name=hand-back]'

afterEach(() => {
  document.body.innerHTML = ''
})

function sharedMine() {
  return new FakeTakeoverService([userControl({ sessionId: 'mine' })])
}

const marks = ({ wrapper }: MountedSharing) =>
  wrapper.findAll('[data-tab]').map((tab) => tab.find('.shared-mark').exists())

const isConfirmOff = ({ wrapper }: MountedSharing) =>
  wrapper.get<HTMLButtonElement>(confirm).element.disabled

test('a tab of the user on screen can be shared, once they read what that means', async () => {
  const mounted = await mountSharing()
  const { wrapper, sharing, click } = mounted
  expect(wrapper.findAll(offer)).toHaveLength(1)
  expect(marks(mounted)).toEqual([false, false, false])
  await click(offer)
  const text = wrapper.get('dialog').text()
  expect(text).toContain('Share web-1 with an agent?')
  expect(text).toContain('The agent does not get what the terminal shows now.')
  expect(text).toContain(
    'it can read everything the terminal shows from now on, with what you type',
  )
  expect(text).toContain('The agent types nothing before you hand the terminal over')
  expect(text).toContain('sudo then asks for your password again')
  expect(sharing.calls).toEqual([])
  await click(confirm)
  expect(sharing.calls).toEqual(['share mine with agent-a'])
  expect(wrapper.find('dialog').exists()).toBe(false)
})

test('nothing offers to share the tab of the agent, a hidden one or one that ended', async () => {
  const { wrapper, tabs, terminal } = await mountSharing()
  const agents = tabs.tabs.find((tab) => tab.opener === 'agent')
  tabs.activate(agents?.tabId ?? '')
  await flushPromises()
  expect(wrapper.find(offer).exists()).toBe(false)
  tabs.activate(tabs.tabs[2]?.tabId ?? '')
  terminal.end('exited', 'mine')
  await flushPromises()
  expect(wrapper.find(offer).exists()).toBe(false)
})

test('with more than one agent the user has to choose', async () => {
  const agents = [shareAgent('AGENTONE-rest', { sessions: 2 }), shareAgent('AGENTTWO-rest')]
  const mounted = await mountSharing({ sharing: new FakeShareService(agents) })
  await mounted.click(offer)
  expect(isConfirmOff(mounted)).toBe(true)
  expect(mounted.wrapper.get('dialog').text()).toMatch(
    /Agent AGENTONE, connected at .*, 2 sessions/,
  )
  await mounted.wrapper.findAll('[name=share-agent]')[1]?.setValue(true)
  expect(isConfirmOff(mounted)).toBe(false)
  await mounted.click(confirm)
  expect(mounted.sharing.calls).toEqual(['share mine with AGENTTWO-rest'])
})

test('without an agent there is nobody to share with', async () => {
  const mounted = await mountSharing({ sharing: new FakeShareService([]) })
  await mounted.click(offer)
  expect(mounted.wrapper.get('dialog').text()).toContain('No agent is connected.')
  expect(isConfirmOff(mounted)).toBe(true)
})

test.each([
  ['share.no_saved_host', 'belongs to no saved host'],
  ['share.host_not_enabled', 'The agent is not allowed on this host'],
  ['share.no_integration', 'cannot tell when the agent may type'],
])('says why a tab cannot be shared (%s)', async (code, why) => {
  const mounted = await mountSharing()
  mounted.sharing.error = new Error('x', { cause: { code, detail: 'x' } })
  await mounted.click(offer)
  expect(mounted.wrapper.get('dialog [role=alert]').text()).toContain(why)
  expect(isConfirmOff(mounted)).toBe(true)
  await mounted.click('[name=cancel-share]')
  expect(mounted.wrapper.find('dialog').exists()).toBe(false)
})

test('a shared tab is marked, starts with the user in control and can be handed over', async () => {
  const mounted = await mountSharing({ takeover: sharedMine() })
  const { wrapper, takeover } = mounted
  expect(marks(mounted)).toEqual([false, false, true])
  expect(wrapper.find(offer).exists()).toBe(false)
  const banner = wrapper.findAll('[data-panel]')[2]?.get('.takeover')
  expect(banner?.text()).toContain('You control this terminal.')
  expect(banner?.text()).toContain('types nothing here before you hand it over')
  expect(banner?.text()).toContain('sudo asks for your password again')
  expect(wrapper.get(handOver).text()).toBe('Hand over to the agent')
  await mounted.click(handOver)
  expect(takeover.handedBack).toEqual(['mine'])
  expect(banner?.text()).toContain('The agent controls this terminal.')
  expect(wrapper.find(stop).exists()).toBe(true)
})

test('the banner says at once that the user is in control of a tab they just shared', async () => {
  const { wrapper, takeover } = await mountSharing()
  takeover.change(userControl({ sessionId: 'mine', blocked: 'command_running' }))
  await wrapper.vm.$nextTick()
  const shown = wrapper.findAll('[data-panel]')[2]?.get('.takeover')
  expect(shown?.attributes('data-holder')).toBe('user')
})

test('sharing ends with a click, and the tab is as it was', async () => {
  const mounted = await mountSharing({ takeover: sharedMine() })
  await mounted.click(stop)
  expect(mounted.sharing.calls).toEqual(['stop mine'])
  mounted.takeover.change(userControl({ sessionId: 'mine', agentGone: true }))
  await flushPromises()
  expect(marks(mounted)).toEqual([false, false, false])
  expect(mounted.wrapper.findAll('[data-panel]')[2]?.find('.takeover').exists()).toBe(false)
  expect(mounted.wrapper.find(offer).exists()).toBe(true)
  expect(mounted.tabs.tabs).toHaveLength(3)
})

test('why sharing did not end is told', async () => {
  const mounted = await mountSharing({ takeover: sharedMine() })
  mounted.sharing.error = new Error('x', { cause: { code: 'share.session_over', detail: 'x' } })
  await mounted.click(stop)
  expect(mounted.wrapper.get('.takeover [role=alert]').text()).toContain('already ended')
})

test('a reconnection does not share the new session', async () => {
  const mounted = await mountSharing({ takeover: sharedMine() })
  mounted.terminal.end('connection_lost', 'mine')
  await flushPromises()
  expect(marks(mounted)).toEqual([false, false, false])
  mounted.tabs.replaceSession(mounted.terminal, mounted.mine, liveSession('again'))
  await flushPromises()
  expect(marks(mounted)).toEqual([false, false, false])
  expect(mounted.wrapper.find(stop).exists()).toBe(false)
})

test('a question whose session ended does not come back with the next one', async () => {
  const mounted = await mountSharing()
  await mounted.click(offer)
  expect(mounted.wrapper.find('dialog').exists()).toBe(true)
  mounted.terminal.end('connection_lost', 'mine')
  await flushPromises()
  expect(mounted.wrapper.find('dialog').exists()).toBe(false)
  mounted.tabs.replaceSession(mounted.terminal, mounted.mine, liveSession('again'))
  await flushPromises()
  expect(mounted.wrapper.find(offer).exists()).toBe(true)
  expect(mounted.wrapper.find('dialog').exists()).toBe(false)
})

test('neither the mark nor its buttons take the focus or a key of the terminal', async () => {
  const mounted = await mountSharing()
  const input = useMyTerminal(mounted)
  await typeKeys('ls\n')
  mounted.takeover.change(userControl({ sessionId: 'mine' }))
  await flushPromises()
  expect(document.activeElement).toBe(input)
  await typeKeys('y \n')
  expect(mounted.terminal.typed.join('')).toBe('ls\ry \r')
  // A click on it leaves the keyboard to the terminal, so Enter is no second click.
  await pressMouseOn(mounted, stop)
  expect(document.activeElement).toBe(input)
  await typeKeys('\n')
  expect(mounted.sharing.calls).toEqual(['stop mine'])
  mounted.takeover.change(userControl({ sessionId: 'mine', agentGone: true }))
  await flushPromises()
  expect(document.activeElement).toBe(input)
  expect(mounted.wrapper.find('dialog').exists()).toBe(false)
})

test('a click on Share leaves the keyboard to the terminal, and the question to No', async () => {
  const mounted = await mountSharing()
  const input = useMyTerminal(mounted)
  const pressed = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
  mounted.wrapper.get(offer).element.dispatchEvent(pressed)
  expect(pressed.defaultPrevented).toBe(true)
  await pressMouseOn(mounted, offer)
  // Whatever they still type for the terminal goes to the button that shares nothing.
  const cancel = mounted.wrapper.get('[name=cancel-share]')
  expect([input, cancel.element]).toContain(document.activeElement)
  expect(cancel.attributes('autofocus')).toBeDefined()
  expect(mounted.wrapper.get(confirm).attributes('autofocus')).toBeUndefined()
})

test('keys pressed with nothing focused share nothing and stop nothing', async () => {
  const mounted = await mountSharing({ takeover: sharedMine() })
  for (const key of ['Enter', ' ', 'y', 'Escape']) await pressDown(key)
  expect(mounted.sharing.calls).toEqual([])
})
