import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { FakeChatEngineStorage } from '../../../services/chat/__tests__/FakeChatEngineStorage'
import { chatServices, mountChat } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

/** The chat with the menu of the model open. */
async function mountEngineChoice(services = chatServices()) {
  const chat = await mountChat(services)
  const { wrapper } = chat
  const chip = () => wrapper.get('[name=chat-engine]')
  const pick = (index: number) =>
    wrapper.findAll('[name=chat-model-option]')[index]?.trigger('click')
  const efforts = () => wrapper.findAll('[name=chat-effort]')
  await chip().trigger('click')
  return { ...chat, chip, pick, efforts }
}

it('sends the next message to the model and effort that were chosen', async () => {
  const { wrapper, chip, pick, efforts, write, chat, engines } = await mountEngineChoice()
  expect(chip().text()).toBe('Opus 5.6')
  expect(wrapper.get('[role=menu]').text()).toContain('What Claude Code uses here, now Opus 5.6')
  await pick(2)
  await efforts()[3]?.trigger('click')
  expect(chip().text()).toBe('Sonnet 5.6 · Extra')
  expect(wrapper.find('[role=menu]').exists()).toBe(true)
  await write('Is it full?')
  expect(chat.sent).toMatchObject([{ text: 'Is it full?', model: 'sonnet', effort: 'xhigh' }])
  expect(engines.saved).toEqual({ model: 'sonnet', effort: 'xhigh' })
})

it('goes back to the effort of Claude Code, and the menu stays', async () => {
  const services = {
    ...chatServices(),
    engines: new FakeChatEngineStorage({ model: '', effort: 'max' }),
  }
  const { wrapper, chip, engines } = await mountEngineChoice(services)
  expect(chip().text()).toBe('Opus 5.6 · Max')
  await wrapper.get('[name=chat-effort-default]').trigger('click')
  expect([chip().text(), engines.saved.effort]).toEqual(['Opus 5.6', ''])
  expect(wrapper.find('[name=chat-effort-default]').exists()).toBe(false)
  expect(wrapper.find('[role=menu]').exists()).toBe(true)
})

it('has no effort for a model without one', async () => {
  const services = {
    ...chatServices(),
    engines: new FakeChatEngineStorage({ model: 'opus', effort: 'low' }),
  }
  const { chip, pick, efforts } = await mountEngineChoice(services)
  expect(efforts()).toHaveLength(5)
  await pick(3)
  expect([chip().text(), efforts().length]).toEqual(['Haiku 4.5', 0])
})

it('says why there are no models, and asks again', async () => {
  const services = chatServices()
  services.chat.error = new Error('x', { cause: { code: 'chat.models_unread', detail: '' } })
  const { wrapper, chip, chat } = await mountEngineChoice(services)
  expect([chip().text(), wrapper.text().includes('did not list its models')]).toEqual([
    'Model',
    true,
  ])
  chat.error = null
  await wrapper.get('[name=load-models]').trigger('click')
  await flushPromises()
  expect(chip().text()).toBe('Opus 5.6')
})

it('shows a chosen model that Claude Code no longer lists', async () => {
  const services = {
    ...chatServices(),
    engines: new FakeChatEngineStorage({ model: 'old', effort: 'low' }),
  }
  const { wrapper, chip } = await mountEngineChoice(services)
  expect(chip().text()).toBe('old')
  expect(wrapper.find('[role=menuitemradio][aria-checked=true]').exists()).toBe(false)
})

it('stays open for a click between its buttons, and closes for one beside it', async () => {
  const { wrapper, chip, field } = await mountEngineChoice()
  const menu = wrapper.get<HTMLElement>('.menu')
  await chip().trigger('focusout', { relatedTarget: menu.element })
  expect(menu.attributes('tabindex')).toBe('-1')
  expect(wrapper.find('[role=menu]').exists()).toBe(true)
  await chip().trigger('focusout', { relatedTarget: field().element })
  expect(wrapper.find('[role=menu]').exists()).toBe(false)
})
