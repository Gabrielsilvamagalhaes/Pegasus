import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { chatServices, mountChat, openTabs } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

/** The chat with the tab of web-1 in front, and `pick`, which chooses a mode in the menu. */
async function mountModeChoice(services = chatServices()) {
  const opened = openTabs()
  const chat = await mountChat(services)
  const chip = () => chat.wrapper.get('[name=chat-mode]')
  const pick = async (index: number) => {
    await chip().trigger('click')
    await chat.wrapper.findAll('[name=chat-mode-option]')[index]?.trigger('click')
    await flushPromises()
  }
  const dialog = () => chat.wrapper.get<HTMLDialogElement>('dialog')
  return { ...opened, ...chat, chip, pick, dialog }
}

it('turns auto mode on once its risks are accepted, and off at once', async () => {
  const { wrapper, chip, pick, dialog, policies } = await mountModeChoice()
  expect(chip().text()).toBe('Request approval')
  await pick(1)
  expect(dialog().element.open).toBe(true)
  expect(dialog().text()).toContain('Turn on auto mode for web-1?')
  expect(dialog().text()).toContain('starts with the next command')
  expect(policies.policies).toEqual({})
  await wrapper.get('[name=accept-auto-mode]').trigger('click')
  await flushPromises()
  expect([chip().text(), policies.policies.b?.level]).toEqual(['Auto mode', 'automatic'])
  await pick(0)
  expect(dialog().element.open).toBe(false)
  expect([chip().text(), policies.policies.b?.level]).toEqual(['Request approval', 'allowlist'])
})

it('changes nothing when the risks are refused', async () => {
  const { wrapper, chip, pick, dialog, policies } = await mountModeChoice()
  await pick(1)
  await wrapper.get('[name=refuse-auto-mode]').trigger('click')
  expect([dialog().element.open, chip().text()]).toEqual([false, 'Request approval'])
  expect(policies.policies).toEqual({})
})

it('is about the host in the question, also when another tab comes to the front', async () => {
  const services = chatServices()
  services.access.allowed.add('a')
  const { wrapper, tabs, db, pick, dialog, policies } = await mountModeChoice(services)
  await pick(1)
  tabs.activate(db)
  await flushPromises()
  expect(dialog().text()).toContain('Turn on auto mode for web-1?')
  await wrapper.get('[name=accept-auto-mode]').trigger('click')
  await flushPromises()
  expect(Object.keys(policies.policies)).toEqual(['b'])
})

it('is not there for a tab the agent cannot use', async () => {
  const { wrapper, tabs, db } = await mountModeChoice()
  tabs.activate(db)
  await flushPromises()
  expect(wrapper.find('[name=chat-mode]').exists()).toBe(false)
})

it('tells when the mode could not be saved', async () => {
  const { wrapper, chip, pick, policies } = await mountModeChoice()
  await pick(1)
  policies.error = new Error('x', { cause: { code: 'policy.storage', detail: 'disk full' } })
  await wrapper.get('[name=accept-auto-mode]').trigger('click')
  await flushPromises()
  expect(wrapper.get('.failure').text()).toContain('disk full')
  expect(chip().text()).toBe('Request approval')
})

it.each(['chat-mode', 'chat-tab', 'chat-engine'])(
  'opens the menu of %s on a pane of glass',
  async (name) => {
    const services = chatServices()
    services.isGlass.value = true
    const { wrapper } = await mountModeChoice(services)
    await wrapper.get(`[name=${name}]`).trigger('click')
    const pane = wrapper.get('[data-glass=over]:has([role=menu])')
    expect(pane.find(':scope > canvas.glass-plate').exists()).toBe(true)
    // What scrolls cuts off the glass in it.
    expect(pane.find('[role=menu] .glass-plate').exists()).toBe(false)
  },
)
