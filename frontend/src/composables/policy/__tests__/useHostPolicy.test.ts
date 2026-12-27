import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import { useHostPolicy } from '../useHostPolicy'

async function readPolicy(service = new FakePolicyService()) {
  const policy = useHostPolicy(service, 'a')
  expect(policy.ready.value).toBe(false)
  await flushPromises()
  return { service, policy }
}

test('shows the saved policy, one entry per line', async () => {
  const { policy } = await readPolicy()
  expect(policy.saved.value?.level).toBe('allowlist')
  expect([policy.typed.value, policy.ready.value]).toEqual(['ls\npwd', true])
})

test('a new level is saved without what is only typed', async () => {
  const { service, policy } = await readPolicy()
  policy.typed.value = 'ls\nhalf typed'
  await policy.chooseLevel('approve_all')
  expect(service.policies.a).toEqual({ level: 'approve_all', allowlist: ['ls', 'pwd'] })
  expect(policy.typed.value).toBe('ls\nhalf typed')
})

test('saves the typed list and restores the default one', async () => {
  const { service, policy } = await readPolicy()
  policy.typed.value = 'docker ps\nuptime'
  await policy.saveAllowlist()
  expect(service.policies.a).toEqual({ level: 'allowlist', allowlist: ['docker ps', 'uptime'] })
  await policy.restoreAllowlist()
  expect(service.policies.a?.allowlist).toEqual(['ls', 'pwd'])
  expect(policy.typed.value).toBe('ls\npwd')
})

test('a change that failed keeps the saved policy and what was typed', async () => {
  const { service, policy } = await readPolicy()
  service.error = new Error('disk full')
  policy.typed.value = 'ls;'
  await policy.saveAllowlist()
  await policy.chooseLevel('automatic')
  expect(policy.saved.value?.level).toBe('allowlist')
  expect([policy.typed.value, policy.ready.value]).toEqual(['ls;', true])
  expect(policy.failure.value?.detail).toBe('disk full')
})

test('a policy that cannot be read cannot be changed', async () => {
  const service = new FakePolicyService()
  service.error = new Error('disk full')
  const { policy } = await readPolicy(service)
  expect([policy.saved.value, policy.ready.value]).toEqual([null, false])
  expect(policy.failure.value?.detail).toBe('disk full')
})
