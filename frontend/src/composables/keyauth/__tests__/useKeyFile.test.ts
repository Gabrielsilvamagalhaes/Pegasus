import { expect, test } from 'vitest'
import { ref } from 'vue'
import { FakeKeyAuthService } from '../../../services/keyauth/__tests__/FakeKeyAuthService'
import type { KeyFacts } from '../../../types/keyauth/authentication'
import { useKeyFile } from '../useKeyFile'

const ed25519: KeyFacts = { algorithm: 'ssh-ed25519', hasPassphrase: true }

function start() {
  const service = new FakeKeyAuthService()
  const path = ref('')
  let changes = 0
  const file = useKeyFile(service, path, () => {
    changes += 1
  })
  return { service, path, file, changes: () => changes }
}

test('puts the chosen file in the form and says what it is', async () => {
  const { service, path, file, changes } = start()
  service.chosen = '~/.ssh/id'
  service.files.set('~/.ssh/id', ed25519)
  await file.choose()
  expect([path.value, changes()]).toEqual(['~/.ssh/id', 1])
  expect(file.facts.value).toEqual(ed25519)
})

test('keeps the path when nothing was chosen', async () => {
  const { path, file, changes } = start()
  path.value = '/keys/id'
  await file.choose()
  expect([path.value, changes()]).toEqual(['/keys/id', 0])
})

test('explains a dialog that did not open', async () => {
  const { service, file } = start()
  service.error = new Error('x', { cause: { code: 'keyauth.dialog', detail: 'x' } })
  await file.choose()
  expect(file.failure.value?.code).toBe('keyauth.dialog')
})

test('an answer about an earlier path says nothing of the one typed since', async () => {
  const { service, path, file } = start()
  service.files.set('/keys/id', ed25519)
  path.value = '/keys/id'
  const earlier = file.check()
  file.forget()
  await earlier
  expect(file.facts.value).toBeNull()
})
