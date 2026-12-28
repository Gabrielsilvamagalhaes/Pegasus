import { getActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { type MountedHosts, mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'
import { componentStates, holdsSecret } from './secretSearch'

const { created } = vi.hoisted(() => ({ created: [] as unknown[] }))
vi.mock('vue', async (original) => {
  const { recordingVue } = await import('./secretSearch')
  return recordingVue(await original(), created)
})

const logged = ['debug', 'log', 'info', 'warn', 'error'] as const
beforeEach(() => {
  created.length = 0
  for (const name of logged) vi.spyOn(console, name)
})
afterEach(() => vi.restoreAllMocks())

/** Every place of the frontend a password could be kept in or shown on. */
function leaks({ wrapper }: MountedHosts): string[] {
  const calls = logged.map((name) => vi.mocked(console[name]).mock.calls)
  const places: Record<string, unknown> = {
    'component state': componentStates(wrapper.vm.$.subTree),
    'state created anywhere': created,
    stores: getActivePinia()?.state.value,
    storage: [{ ...window.localStorage }, { ...window.sessionStorage }],
    page: wrapper.html(),
    console: calls,
  }
  return Object.keys(places).filter((place) => holdsSecret(places[place], 's3cret'))
}

test('the search finds a secret wherever Vue can keep one', async () => {
  const { ref, reactive } = await import('vue')
  ref({ nested: ['s3cret'] })
  expect(holdsSecret(created, 's3cret')).toBe(true)
  expect(holdsSecret([new Map([['a', reactive({ b: 's3cret' })]])], 's3cret')).toBe(true)
  const mounted = await mountHosts()
  await mounted.wrapper.get('[name=host-filter]').setValue('s3cret')
  expect(leaks(mounted)).toEqual(['component state', 'state created anywhere', 'stores'])
})

test('a password typed in a question reaches the service and nothing else', async () => {
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true)
  const { credentials, wrapper, submit, click } = mounted
  await click('[data-host=a] [name=connect]')
  credentials.ask()
  await click('[data-host=a] [name=connect]')
  await wrapper.get('[name=credential]').setValue('s3cret')
  expect(leaks(mounted)).toEqual([])
  credentials.error = codedError('credentials.question_expired')
  await submit('[role=dialog]')
  expect(wrapper.get('[role=dialog] [role=alert]').text()).toContain('no longer waiting')
  expect(wrapper.get<HTMLInputElement>('[name=credential]').element.value).toBe('')
  expect(leaks(mounted)).toEqual([])
  credentials.error = null
  await wrapper.get('[name=credential]').setValue('s3cret')
  await submit('[role=dialog]')
  expect(credentials.answers).toEqual([{ id: 'q1', secret: 's3cret', save: false }])
  expect(leaks(mounted)).toEqual([])
})

test('a password typed in the host form reaches the service and nothing else', async () => {
  const mounted = await mountHosts()
  const { credentials, wrapper, submit, click } = mounted
  await click('[data-host=a] [name=edit]')
  await wrapper.get('[name=saved-password]').setValue('s3cret')
  expect(leaks(mounted)).toEqual([])
  await submit('.editor form')
  expect(credentials.passwords.get('a')).toBe('s3cret')
  expect(leaks(mounted)).toEqual([])
})

test('a sudo password typed in the host form reaches the service and nothing else', async () => {
  const mounted = await mountHosts()
  const { wrapper, submit, click } = mounted
  await click('[data-host=b] [name=edit]')
  await wrapper.get('[name=saved-sudo-password]').setValue('s3cret')
  expect(leaks(mounted)).toEqual([])
  await submit('.editor form')
  expect(wrapper.find('.editor').exists()).toBe(false)
  expect(leaks(mounted)).toEqual([])
})
