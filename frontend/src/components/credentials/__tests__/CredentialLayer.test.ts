import { flushPromises } from '@vue/test-utils'
import { getActivePinia } from 'pinia'
import { afterEach, expect, test, vi } from 'vitest'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'

const prompt = '[role=dialog]'
const secret = '[name=credential]'

afterEach(() => vi.restoreAllMocks())

async function mountAsked(question = {}) {
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true)
  mounted.credentials.ask(question)
  await flushPromises()
  return mounted
}

/** Everything a password could be kept in or shown on. */
function frontendState(html: string): string {
  const stored = JSON.stringify({ ...window.localStorage, ...window.sessionStorage })
  return [JSON.stringify(getActivePinia()?.state.value), stored, html].join('\n')
}

test('the typed password reaches the service and nothing else', async () => {
  const logged = [vi.spyOn(console, 'info'), vi.spyOn(console, 'error'), vi.spyOn(console, 'warn')]
  const { credentials, wrapper, submit } = await mountAsked()
  const states: string[] = []
  await wrapper.get(secret).setValue('s3cret')
  states.push(frontendState(wrapper.html()))
  credentials.error = codedError('credentials.question_expired')
  await submit(prompt)
  states.push(frontendState(wrapper.html()))
  expect(wrapper.get(`${prompt} [role=alert]`).text()).toContain('no longer waiting')
  expect(wrapper.get<HTMLInputElement>(secret).element.value).toBe('')
  credentials.error = null
  await wrapper.get(secret).setValue('s3cret')
  await submit(prompt)
  states.push(frontendState(wrapper.html()), JSON.stringify(logged.map((spy) => spy.mock.calls)))
  expect(credentials.answers).toEqual([{ id: 'q1', secret: 's3cret', save: false }])
  expect(states.join('\n')).toContain('questionId')
  expect(states.join('\n')).not.toContain('s3cret')
})

test('a rejected saved password is explained and can be replaced', async () => {
  const { credentials, wrapper, submit } = await mountAsked({ reason: 'rejected', saved: true })
  expect(wrapper.get(prompt).text()).toContain('The server refused the last password.')
  expect(wrapper.get(prompt).text()).toContain('Replace the one saved in the system keyring')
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
  credentials.refuseSaving({ hostId: 'a', label: 'db-1', failure })
  await flushPromises()
  const notice = wrapper.get('.notice').text()
  expect(notice).toContain('The password of db-1 was not saved. No system keyring was found')
  await click('[name=dismiss-notice]')
  expect(wrapper.find('.notice').exists()).toBe(false)
})
