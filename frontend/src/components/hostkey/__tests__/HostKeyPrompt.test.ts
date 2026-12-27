import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeHostKeyService,
  webKeyQuestion,
} from '../../../services/hostkey/__tests__/FakeHostKeyService'
import { hostKeyServiceKey } from '../../../services/hostkey/hostKeyService'
import HostKeyPrompt from '../HostKeyPrompt.vue'

beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }))
afterEach(() => vi.useRealTimers())

async function mountPrompt() {
  const service = new FakeHostKeyService()
  const wrapper = mount(HostKeyPrompt, {
    attachTo: document.body,
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: { [hostKeyServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  return { service, wrapper }
}

/** Draws the dialog and passes the time in which it ignores stray input. */
async function becomeReady() {
  await flushPromises()
  vi.advanceTimersByTime(1000)
  await flushPromises()
}

test('shows what identifies the server, in a modal dialog', async () => {
  const { service, wrapper } = await mountPrompt()
  expect(wrapper.find('dialog').exists()).toBe(false)
  service.ask(webKeyQuestion())
  await flushPromises()
  const shown = wrapper.findAll('dd').map((value) => value.text())
  expect(shown).toEqual(['web.example:2222', 'ssh-ed25519', 'SHA256:q1'])
  expect(wrapper.get('dialog').element.open).toBe(true)
})

// The question also follows a forgotten or refused key, when an attack is likelier.
test('says that no key is stored, not that nobody connected before', async () => {
  const { service, wrapper } = await mountPrompt()
  service.ask(webKeyQuestion())
  await flushPromises()
  expect(wrapper.text()).toContain('Pegasus has no key stored for web.example:2222.')
  expect(wrapper.text()).not.toMatch(/first/i)
})

test.each([
  ['[name=trust-key]', 'click', true],
  ['[name=refuse-key]', 'click', false],
  ['dialog', 'cancel', false],
])('%s %s answers %s and closes', async (selector, event, trusted) => {
  const { service, wrapper } = await mountPrompt()
  service.ask(webKeyQuestion())
  await becomeReady()
  await wrapper.get(selector).trigger(event)
  await flushPromises()
  expect(service.answers).toEqual([['q1', trusted]])
  expect(wrapper.find('dialog').exists()).toBe(false)
})

test('input meant for the previous question or the terminal answers nothing', async () => {
  const { service, wrapper } = await mountPrompt()
  service.ask(webKeyQuestion('q1'))
  await becomeReady()
  await wrapper.get('[name=trust-key]').trigger('click')
  await flushPromises()
  service.ask(webKeyQuestion('q2'))
  await flushPromises()
  await wrapper.get('[name=trust-key]').trigger('click')
  await wrapper.get('dialog').trigger('cancel')
  expect(service.answers).toEqual([['q1', true]])
  expect(wrapper.text()).toContain('SHA256:q2')
})

test('closes when the connection stops waiting', async () => {
  const { service, wrapper } = await mountPrompt()
  service.ask(webKeyQuestion())
  await flushPromises()
  service.settle('q1')
  await flushPromises()
  expect(wrapper.find('dialog').exists()).toBe(false)
  expect(service.answers).toEqual([])
})

test('explains an answer that did not arrive, and lets it be repeated', async () => {
  const { service, wrapper } = await mountPrompt()
  service.ask(webKeyQuestion())
  await becomeReady()
  service.error = new Error('bridge down')
  await wrapper.get('[name=trust-key]').trigger('click')
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain('bridge down')
  service.error = null
  await wrapper.get('[name=trust-key]').trigger('click')
  await flushPromises()
  expect(service.answers).toEqual([['q1', true]])
})
