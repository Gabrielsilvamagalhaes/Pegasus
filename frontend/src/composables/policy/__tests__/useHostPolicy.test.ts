import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import type { HostSavedHook } from '../../hosts/useHostForm'
import { useHostPolicy } from '../useHostPolicy'

/** The policy in a form, and `submit`, which saves that form. */
async function readPolicy(service = new FakePolicyService()) {
  const hooks: HostSavedHook[] = []
  const form = {
    onSaved: (hook: HostSavedHook) => hooks.push(hook),
    beforeSave: () => {},
    describeLogin: () => {},
    noteChange: () => {},
  }
  const policy = useHostPolicy(service, form, 'a')
  expect(policy.ready.value).toBe(false)
  await flushPromises()
  const [host] = savedHosts()
  if (!host) throw new Error('fixture is empty')
  const submit = async () => {
    for (const hook of hooks) await hook(host)
  }
  return { service, policy, submit }
}

test('shows the saved policy, one entry per line', async () => {
  const { policy } = await readPolicy()
  expect([policy.level.value, policy.typed.value]).toEqual(['allowlist', 'ls\npwd'])
  expect(policy.ready.value).toBe(true)
})

test('a form saved without a change writes no policy', async () => {
  const { service, submit } = await readPolicy()
  await submit()
  expect(service.policies).toEqual({})
})

test('the level and the list are saved with the form, not before', async () => {
  const { service, policy, submit } = await readPolicy()
  policy.level.value = 'approve_all'
  policy.typed.value = 'docker ps\nls'
  expect(service.policies).toEqual({})
  await submit()
  expect(service.policies.a).toEqual({ level: 'approve_all', allowlist: ['docker ps', 'ls'] })
})

test('restoring the default list only fills the field', async () => {
  const { service, policy, submit } = await readPolicy()
  policy.typed.value = 'uptime'
  await submit()
  await policy.restoreAllowlist()
  expect(policy.typed.value).toBe('ls\npwd')
  expect(service.policies.a?.allowlist).toEqual(['uptime'])
})

test('lines the host lost with its login do not come back with the edit', async () => {
  const service = new FakePolicyService()
  service.policies.a = { level: 'allowlist', allowlist: ['ls', 'make test'] }
  const { policy, submit } = await readPolicy(service)
  policy.typed.value = 'ls\nmake test\nuptime'
  service.policies.a = { level: 'allowlist', allowlist: ['ls'] }
  await submit()
  expect(service.policies.a).toEqual({ level: 'allowlist', allowlist: ['ls', 'uptime'] })
  expect(policy.typed.value).toBe('ls\nuptime')
})

test('a new level alone leaves the list as the host has it by then', async () => {
  const service = new FakePolicyService()
  service.policies.a = { level: 'allowlist', allowlist: ['ls', 'make test'] }
  const { policy, submit } = await readPolicy(service)
  policy.level.value = 'approve_all'
  service.policies.a = { level: 'allowlist', allowlist: ['ls'] }
  await submit()
  expect(service.policies.a).toEqual({ level: 'approve_all', allowlist: ['ls'] })
})

test('reading it again keeps what the user changed', async () => {
  const { service, policy } = await readPolicy()
  policy.level.value = 'approve_all'
  service.policies.a = { level: 'automatic', allowlist: ['ls'] }
  await policy.refresh()
  expect([policy.level.value, policy.typed.value]).toEqual(['approve_all', 'ls'])
})

test('a refused change is thrown for the form and stays as typed', async () => {
  const { service, policy, submit } = await readPolicy()
  service.error = new Error('disk full')
  policy.typed.value = 'ls;'
  await expect(submit()).rejects.toBe(service.error)
  expect([policy.typed.value, policy.saved.value?.allowlist]).toEqual(['ls;', ['ls', 'pwd']])
})

test('a policy that cannot be read cannot be changed', async () => {
  const service = new FakePolicyService()
  service.error = new Error('disk full')
  const { policy, submit } = await readPolicy(service)
  expect([policy.saved.value, policy.ready.value]).toEqual([null, false])
  expect(policy.failure.value?.detail).toBe('disk full')
  service.error = null
  policy.level.value = 'automatic'
  await submit()
  expect(service.policies).toEqual({})
})
