import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'

const prompt = '[role=dialog]'

async function mountAsked(question = {}) {
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true)
  mounted.credentials.ask(question)
  await flushPromises()
  return mounted
}

test('a rejected saved password is explained and can be replaced', async () => {
  const { credentials, wrapper, submit } = await mountAsked({ reason: 'rejected', saved: true })
  expect(wrapper.get(prompt).text()).toContain('The server refused the last password.')
  expect(wrapper.get(prompt).text()).toContain('Replace the one saved in the system keyring')
  await wrapper.get('[name=credential]').setValue('s3cret')
  await wrapper.get('[name=save-credential]').setValue(true)
  await submit(prompt)
  expect(credentials.answers[0]?.save).toBe(true)
  expect(wrapper.find(prompt).exists()).toBe(false)
})

test('a question of the agent covers the terminals without taking the keys', async () => {
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true)
  const { credentials, wrapper, click } = mounted
  await click('[data-host=b] [name=connect]')
  credentials.succeed('b')
  await flushPromises()
  const terminalInput = document.body.appendChild(document.createElement('textarea'))
  terminalInput.focus()
  credentials.ask({ opener: 'agent' })
  await flushPromises()
  expect(wrapper.get(prompt).text()).toContain('The agent asked for this session.')
  expect(wrapper.get('.workspace').attributes('inert')).toBeDefined()
  expect(document.activeElement).toBe(terminalInput)
  await click('[data-tab] [name=activate-tab]')
  expect(wrapper.find(prompt).exists()).toBe(true)
  await click('[name=dismiss-credential]')
  expect(credentials.dismissed).toEqual(['q1'])
  expect(wrapper.get('.workspace').attributes('inert')).toBeUndefined()
  terminalInput.remove()
})

test('a question waits under the host editor', async () => {
  const { credentials, wrapper, click } = await mountHosts(undefined, HostWorkspaceLayer, true)
  await click('[name=add-host]')
  credentials.ask()
  await flushPromises()
  expect(wrapper.find('.editor').exists()).toBe(true)
  expect(wrapper.get('.credential-layer').attributes('inert')).toBeDefined()
  await click('.editor [name=close]')
  expect(wrapper.get('.credential-layer').attributes('inert')).toBeUndefined()
})

test('a password that was not saved is explained until dismissed', async () => {
  const { credentials, wrapper, click } = await mountHosts()
  const failure = { code: 'credentials.keyring_unavailable', detail: 'no service', params: {} }
  credentials.refuseSaving({ hostId: 'a', label: 'db-1', kind: 'password', failure })
  await flushPromises()
  const notice = wrapper.get('.notice').text()
  expect(notice).toContain('The password of db-1 was not saved. No system keyring was found')
  await click('[name=dismiss-notice]')
  expect(wrapper.find('.notice').exists()).toBe(false)
})

test('another kind of secret brings its own texts', async () => {
  const translations = createTranslations()
  const kind = { label: 'Badge', missing: 'No badge.', notSaved: 'Badge of {name} lost. {reason}' }
  translations.global.mergeLocaleMessage('en', { credentials: { kind: { badge: kind } } })
  const { credentials, wrapper } = await mountHosts(
    undefined,
    HostWorkspaceLayer,
    false,
    translations,
  )
  credentials.ask({ kind: 'badge' })
  const failure = { code: 'credentials.keyring_locked', detail: 'no', params: {} }
  credentials.refuseSaving({ hostId: 'a', label: 'db-1', kind: 'badge', failure })
  await flushPromises()
  expect(wrapper.get(`${prompt} .secret`).text()).toBe('Badge')
  expect(wrapper.get(`${prompt} [role=status]`).text()).toBe('No badge.')
  const shown = wrapper.get(prompt).text() + wrapper.get('.notice').text()
  expect(shown).toContain('Badge of db-1 lost.')
  expect(shown.toLowerCase()).not.toContain('password')
})
