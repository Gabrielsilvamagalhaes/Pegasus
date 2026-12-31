import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import {
  FakeSshKeyService,
  keyFailure,
} from '../../../services/keyauth/__tests__/FakeSshKeyService'
import { useNewKey } from '../useNewKey'

const secret = { passphrase: 'typed', keepPassphrase: true }

test('suggests a name of the kind until one is typed', async () => {
  const service = new FakeSshKeyService()
  const { name, kind, comment, generate } = useNewKey(service, 'web-1')
  await flushPromises()
  expect([name.value, comment.value]).toEqual(['id_ed25519_web-1', 'ana@laptop'])
  kind.value = 'rsa'
  expect(name.value).toBe('id_rsa_web-1')
  name.value = 'mine'
  kind.value = 'ed25519'
  expect((await generate(secret))?.path).toBe('~/.ssh/mine')
  expect(service.wishes).toEqual([
    { name: 'mine', kind: 'ed25519', comment: 'ana@laptop', ...secret },
  ])
})

test('says why no key was made until the name changes', async () => {
  const service = new FakeSshKeyService()
  service.error = keyFailure('file_taken')
  const { name, failure, making, generate } = useNewKey(service, '')
  expect(await generate(secret)).toBeNull()
  expect([failure.value?.code, making.value]).toEqual(['keyauth.file_taken', false])
  name.value = 'other'
  expect(failure.value).toBeNull()
})
