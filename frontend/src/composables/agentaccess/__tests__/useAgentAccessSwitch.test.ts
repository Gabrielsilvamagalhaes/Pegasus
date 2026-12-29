import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeAgentAccessService } from '../../../services/agentaccess/__tests__/FakeAgentAccessService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import type { HostId } from '../../../types/hosts/host'
import type { HostSavedHook } from '../../hosts/useHostForm'
import { useAgentAccessSwitch } from '../useAgentAccessSwitch'

/** Host `a` of the fixtures, in a form that can be saved. */
async function openSwitch(service: FakeAgentAccessService, id: HostId | null) {
  const hooks: HostSavedHook[] = []
  const state = useAgentAccessSwitch(
    service,
    {
      onSaved: (hook) => hooks.push(hook),
      beforeSave: () => {},
      describeLogin: () => {},
      noteChange: () => {},
    },
    id,
  )
  await flushPromises()
  const [host] = savedHosts()
  if (!host) throw new Error('fixture is empty')
  const save = async () => {
    for (const hook of hooks) await hook(host)
  }
  return { ...state, save }
}

test('a new host starts off, and only turning it on is saved', async () => {
  const service = new FakeAgentAccessService()
  const { allowed, ready, save } = await openSwitch(service, null)
  expect([allowed.value, ready.value]).toEqual([false, true])
  await save()
  expect(service.writes).toEqual([])
  allowed.value = true
  await save()
  await save()
  expect(service.writes).toEqual([{ id: 'a', allowed: true }])
})

test('an existing host shows its value and can be turned off', async () => {
  const service = new FakeAgentAccessService(['a'])
  const { allowed, save } = await openSwitch(service, 'a')
  expect(allowed.value).toBe(true)
  allowed.value = false
  await save()
  expect(service.writes).toEqual([{ id: 'a', allowed: false }])
})

test('a value that could not be read is not overwritten', async () => {
  const service = new FakeAgentAccessService(['a'])
  service.error = new Error('x', { cause: { code: 'agentaccess.storage', detail: 'disk full' } })
  const { ready, failure, save } = await openSwitch(service, 'a')
  expect(ready.value).toBe(false)
  expect(failure.value?.code).toBe('agentaccess.storage')
  service.error = null
  await save()
  expect(service.writes).toEqual([])
})

test('a failed save reaches the form and is tried again', async () => {
  const service = new FakeAgentAccessService()
  const { allowed, save } = await openSwitch(service, 'a')
  allowed.value = true
  service.error = new Error('disk full')
  await expect(save()).rejects.toThrow('disk full')
  service.error = null
  await save()
  expect(service.writes).toEqual([{ id: 'a', allowed: true }])
})
