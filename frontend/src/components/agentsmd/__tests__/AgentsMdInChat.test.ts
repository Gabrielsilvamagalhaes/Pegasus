import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { agentsMdError } from '../../../services/agentsmd/__tests__/FakeAgentsMdService'
import { chatItem } from '../../../services/chat/__tests__/FakeChatService'
import { useAgentsMdStore } from '../../../stores/agentsmd/useAgentsMdStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { chatServices, mountChat, openTabs } from '../../chat/__tests__/mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

afterEach(() => {
  vi.restoreAllMocks()
})

/** Opens the menu of the tab in front, which is of host "b", web-1. */
async function openMenu(services = chatServices()) {
  const mounted = await mountChat(services)
  await mounted.wrapper.get('[name=chat-tab]').trigger('click')
  await flushPromises()
  return mounted
}

test('the menu of the tab opens the file of its host', async () => {
  openTabs()
  const { wrapper } = await openMenu()
  const item = wrapper.get('.menu [name=open-agents-md]')
  expect(item.text()).toBe('Your AGENTS.md for web-1Nothing written yet')
  await item.trigger('click')
  expect(useAgentsMdStore().opened).toMatchObject({ id: 'b', name: 'web-1' })
  expect(wrapper.find('.menu').exists()).toBe(false)
})

test('the menu says that a file cannot be read', async () => {
  openTabs()
  const services = chatServices()
  services.agentsMd.error = agentsMdError('storage')
  const { wrapper } = await openMenu(services)
  expect(wrapper.get('.menu [name=open-agents-md]').text()).toContain('It cannot be read')
})

test('without a tab there is no file to open', async () => {
  const { wrapper } = await openMenu()
  expect(wrapper.find('[name=open-agents-md]').exists()).toBe(false)
})

test('a line shows that the agent read the file, and opens it', async () => {
  openTabs()
  const { wrapper, chat } = await mountChat()
  const rules = { kind: 'rules', state: 'done', text: 'web-1', tool: 'b' } as const
  chat.change({}, [chatItem({ position: 0, ...rules })])
  await flushPromises()
  const line = wrapper.get('[role=log] [name=open-agents-md]')
  expect(line.text()).toBe('Read your AGENTS.md for web-1')
  await line.trigger('click')
  expect(useAgentsMdStore().opened).toEqual({ id: 'b', name: 'web-1' })
  chat.change({}, [chatItem({ position: 0, ...rules, state: 'removed' })])
  await flushPromises()
  expect(line.text()).toContain('is gone')
})

test.each([
  { covers: true, isOpen: false },
  { covers: false, isOpen: true },
])('a chat that covers the editor ($covers) is open after: $isOpen', async ({ covers, isOpen }) => {
  vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: covers } as MediaQueryList)
  openTabs()
  const panel = useChatPanelStore()
  panel.isOpen = true
  const { wrapper } = await openMenu()
  await wrapper.get('.menu [name=open-agents-md]').trigger('click')
  expect(panel.isOpen).toBe(isOpen)
})
