import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { mountChat, openTabs } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

it('sends with Enter, but not with one for a new line or an input method', async () => {
  const { field, chat } = await mountChat()
  await field().setValue('one')
  await field().trigger('keydown', { key: 'Enter', shiftKey: true })
  await field().trigger('keydown', { key: 'Enter', isComposing: true })
  await field().trigger('keydown', { key: 'Enter', repeat: true })
  expect(chat.sent).toEqual([])
  await field().trigger('keydown', { key: 'Enter' })
  await field().trigger('keydown', { key: 'Enter' })
  await flushPromises()
  expect(chat.sent).toHaveLength(1)
})

it('offers to stop beside sending while the agent works', async () => {
  const { wrapper, field, chat } = await mountChat()
  const button = wrapper.get('[name=chat-send]')
  await button.trigger('click')
  expect(chat.sent).toEqual([])
  await field().setValue('one')
  expect(wrapper.find('[name=chat-stop]').exists()).toBe(false)
  await button.trigger('click')
  await flushPromises()
  expect(field().element.placeholder).toBe('Write to the agent while it works')
  expect(button.attributes('aria-disabled')).toBe('true')
  await field().setValue('two')
  await button.trigger('click')
  await flushPromises()
  expect(chat.sent.map(({ text }) => text)).toEqual(['one', 'two'])
  await field().setValue('three')
  await wrapper.get('[name=chat-stop]').trigger('click')
  chat.change({ turn: 'stopping' })
  await flushPromises()
  await field().trigger('keydown', { key: 'Enter' })
  expect([chat.sent.length, chat.calls.at(-1)]).toEqual([2, 'stop'])
  expect(field().element.value).toBe('three')
  expect(document.activeElement).toBe(field().element)
})

it('keeps the text and says why when it was not sent', async () => {
  const { wrapper, field, write, chat } = await mountChat()
  chat.error = new Error('no', { cause: { code: 'chat.blocked', detail: '' } })
  await write('Is it full?')
  expect(field().element.value).toBe('Is it full?')
  expect(wrapper.get('.failure').text()).toContain('You stopped the agent')
})

it('works in the chosen tab, and says why it cannot in another', async () => {
  const { tabs, db } = openTabs()
  const { wrapper, field, write, chat } = await mountChat()
  tabs.activate(db)
  await flushPromises()
  expect(wrapper.get('[name=chat-tab]').text()).toBe('db-1')
  expect(wrapper.text()).toContain('The agent may not use this host')
  await write('Is it full?')
  expect(chat.sent).toEqual([])
  await wrapper.get('[name=chat-tab]').trigger('click')
  const options = wrapper.findAll<HTMLButtonElement>('[name=chat-tab-option]')
  expect(options.map((option) => option.attributes('aria-disabled'))).toEqual([
    undefined,
    undefined,
    'true',
    undefined,
  ])
  await options[2]?.trigger('click')
  expect(wrapper.find('[role=menu]').exists()).toBe(true)
  await options[1]?.trigger('click')
  expect(wrapper.find('[role=menu]').exists()).toBe(false)
  await field().trigger('keydown', { key: 'Enter' })
  expect(chat.sent).toEqual([
    {
      text: 'Is it full?',
      attachments: [],
      hostId: 'b',
      directory: '',
      sessionId: 's-web',
      model: '',
      effort: '',
    },
  ])
})

it('goes through the menu with the keyboard alone', async () => {
  openTabs()
  const { wrapper } = await mountChat()
  const chip = wrapper.get<HTMLButtonElement>('[name=chat-tab]')
  await chip.trigger('click')
  await flushPromises()
  expect(document.activeElement?.textContent).toContain('The tab in front')
  await wrapper.get('[role=menu]').trigger('keydown', { key: 'End' })
  expect(document.activeElement?.textContent).toContain('No tab')
  await wrapper.get('[role=menu]').trigger('keydown', { key: 'Escape' })
  expect(wrapper.find('[role=menu]').exists()).toBe(false)
  expect(document.activeElement).toBe(chip.element)
})

it('takes no focus while a secret is asked for', async () => {
  useSecretEntryStore().open({ id: 'x', name: 'web-1' }, 'window')
  const { field } = await mountChat()
  expect(document.activeElement).not.toBe(field().element)
})
