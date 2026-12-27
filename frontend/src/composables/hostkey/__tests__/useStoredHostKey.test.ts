import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope, reactive } from 'vue'
import { FakeHostKeyService } from '../../../services/hostkey/__tests__/FakeHostKeyService'
import type { HostKeyEndpoint, HostKeyIdentity } from '../../../types/hostkey/hostKey'
import { useStoredHostKey } from '../useStoredHostKey'

function keyNamed(name: string): HostKeyIdentity {
  return { algorithm: 'ssh-ed25519', fingerprint: `SHA256:${name}` }
}

/** Answers `findStored` when the test says so, in any order. */
class SlowHostKeyService extends FakeHostKeyService {
  readonly replies = new Map<string, (key: HostKeyIdentity | null) => void>()

  override findStored({ address }: HostKeyEndpoint): Promise<HostKeyIdentity | null> {
    return new Promise((resolve) => this.replies.set(address, resolve))
  }
}

function follow(service: FakeHostKeyService) {
  const endpoint = reactive({ address: 'one', port: 22 })
  const scope = effectScope()
  const state = scope.run(() => useStoredHostKey(service, () => endpoint))
  if (!state) throw new Error('missing state; expected an active scope')
  return { endpoint, state }
}

test('a slow reply about the previous endpoint is ignored', async () => {
  const service = new SlowHostKeyService()
  const { endpoint, state } = follow(service)
  endpoint.address = 'two'
  await flushPromises()
  service.replies.get('two')?.(keyNamed('two'))
  await flushPromises()
  service.replies.get('one')?.(keyNamed('one'))
  await flushPromises()
  expect(state.stored.value).toEqual(keyNamed('two'))
  expect(state.busy.value).toBe(false)
})

test('forgets the key of the endpoint shown', async () => {
  const service = new FakeHostKeyService()
  service.store({ address: 'one', port: 22 }, keyNamed('one'))
  service.store({ address: 'one', port: 2222 }, keyNamed('other port'))
  const { state } = follow(service)
  await flushPromises()
  expect(state.stored.value).toEqual(keyNamed('one'))
  await state.forget()
  expect(state.stored.value).toBeNull()
  expect([...service.stored.keys()]).toEqual(['one:2222'])
})
