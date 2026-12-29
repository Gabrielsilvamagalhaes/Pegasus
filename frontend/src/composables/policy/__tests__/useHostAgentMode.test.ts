import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { ref } from 'vue'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import type { HostId } from '../../../types/hosts/host'
import { useHostAgentMode } from '../useHostAgentMode'

beforeEach(() => setActivePinia(createPinia()))

async function modeOf(service: FakePolicyService, start: HostId | null = 'a') {
  const hostId = ref(start)
  const state = useHostAgentMode(service, hostId)
  await flushPromises()
  return { hostId, ...state }
}

test('switches to auto mode and back to the level from before, with the same allowlist', async () => {
  const service = new FakePolicyService()
  service.policies.a = { level: 'approve_all', allowlist: ['ls', 'make test'] }
  const { mode, change } = await modeOf(service)
  expect(mode.value).toBe('asking')
  await change('a', 'automatic')
  expect(mode.value).toBe('automatic')
  expect(service.policies.a).toEqual({ level: 'automatic', allowlist: ['ls', 'make test'] })
  await change('a', 'asking')
  expect(service.policies.a).toEqual({ level: 'approve_all', allowlist: ['ls', 'make test'] })
})

test('a host that was automatic from the start goes back to its allowlist', async () => {
  const service = new FakePolicyService()
  service.policies.a = { level: 'automatic', allowlist: ['ls'] }
  const { change } = await modeOf(service)
  await change('a', 'asking')
  expect(service.policies.a).toEqual({ level: 'allowlist', allowlist: ['ls'] })
})

test('follows the host, and knows nothing without one', async () => {
  const service = new FakePolicyService()
  service.policies.b = { level: 'automatic', allowlist: [] }
  const { mode, hostId, change } = await modeOf(service)
  hostId.value = 'b'
  expect(mode.value).toBe('asking')
  await flushPromises()
  expect(mode.value).toBe('automatic')
  await change('a', 'automatic')
  hostId.value = null
  await flushPromises()
  expect(mode.value).toBeNull()
})

test('a level that the login cannot have counts as asking', async () => {
  const service = new FakePolicyService()
  service.canBeAutomatic = false
  service.policies.a = { level: 'automatic', allowlist: [] }
  const { mode, canBeAutomatic } = await modeOf(service)
  expect([mode.value, canBeAutomatic.value]).toEqual(['asking', false])
})

test('reads the mode again when the editor of the hosts closes', async () => {
  const service = new FakePolicyService()
  const { mode } = await modeOf(service)
  const hosts = useHostStore()
  hosts.openEditor(null)
  await flushPromises()
  service.policies.a = { level: 'automatic', allowlist: [] }
  hosts.closeEditor()
  await flushPromises()
  expect(mode.value).toBe('automatic')
})

test('a change that fails is told, and leaves the mode as it was', async () => {
  const service = new FakePolicyService()
  const { mode, failure, isSaving, change } = await modeOf(service)
  service.error = new Error('x', { cause: { code: 'policy.storage', detail: 'disk full' } })
  await change('a', 'automatic')
  expect([mode.value, failure.value?.code, isSaving.value]).toEqual([
    'asking',
    'policy.storage',
    false,
  ])
})
