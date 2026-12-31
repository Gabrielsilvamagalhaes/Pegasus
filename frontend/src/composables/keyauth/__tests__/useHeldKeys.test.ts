import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import { keyFailure } from '../../../services/keyauth/__tests__/FakeSshKeyService'
import { FakeUserAgentService } from '../../../services/keyauth/__tests__/FakeUserAgentService'
import { useHeldKeys } from '../useHeldKeys'
import { useSigningWait } from '../useSigningWait'

const key = { fingerprint: 'SHA256:a', algorithm: 'ssh-ed25519', bits: 0, name: 'ana' }

test('reads the keys at once and again when asked', async () => {
  const service = new FakeUserAgentService([key])
  const { keys, failure, reading, read } = useHeldKeys(service)
  expect(reading.value).toBe(true)
  await flushPromises()
  expect([keys.value, reading.value]).toEqual([[key], false])
  service.error = keyFailure('agent_missing')
  await read()
  expect([keys.value, failure.value?.code]).toEqual([null, 'keyauth.agent_missing'])
  service.error = null
  await read()
  expect([keys.value, failure.value]).toEqual([[key], null])
})

test('follows a signature that waits until its owner goes', async () => {
  const service = new FakeUserAgentService()
  const scope = effectScope()
  const wait = scope.run(() => useSigningWait(service))
  service.announce(true)
  expect(wait?.waiting.value).toBe(true)
  await wait?.cancel()
  service.announce(false)
  expect([wait?.waiting.value, service.cancelled]).toEqual([false, 1])
  scope.stop()
  expect(service.listeners.size).toBe(0)
})
