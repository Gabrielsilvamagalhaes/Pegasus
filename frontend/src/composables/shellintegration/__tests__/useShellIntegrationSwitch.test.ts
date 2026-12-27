import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeShellIntegrationService } from '../../../services/shellintegration/__tests__/FakeShellIntegrationService'
import { useShellIntegrationSwitch } from '../useShellIntegrationSwitch'

test('saves a change at once', async () => {
  const service = new FakeShellIntegrationService()
  const { isOn, ready, change } = useShellIntegrationSwitch(service, 'a')
  expect(ready.value).toBe(false)
  await flushPromises()
  expect([isOn.value, ready.value]).toEqual([true, true])
  await change(false)
  expect(isOn.value).toBe(false)
  expect(service.off.has('a')).toBe(true)
})

test('a change that failed shows what is still saved', async () => {
  const service = new FakeShellIntegrationService()
  const { isOn, ready, failure, change } = useShellIntegrationSwitch(service, 'a')
  await flushPromises()
  service.error = new Error('disk full')
  await change(false)
  expect([isOn.value, ready.value]).toEqual([true, true])
  expect(failure.value?.detail).toBe('disk full')
})

test('a switch that cannot be read cannot be changed', async () => {
  const service = new FakeShellIntegrationService()
  service.error = new Error('disk full')
  const { ready, failure } = useShellIntegrationSwitch(service, 'a')
  await flushPromises()
  expect(ready.value).toBe(false)
  expect(failure.value?.detail).toBe('disk full')
})
