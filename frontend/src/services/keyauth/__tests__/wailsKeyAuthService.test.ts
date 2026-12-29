import { expect, test } from 'vitest'
import type { KeyFacts } from '../../../types/keyauth/authentication'
import { createWailsKeyAuthService, type KeyAuthBindings } from '../wailsKeyAuthService'

class FakeKeyAuthBindings implements KeyAuthBindings {
  readonly saved: Record<string, { method: string; keyPath: string }> = {}

  async HostAuthentication(id: string): Promise<{ method: string; keyPath: string }> {
    return this.saved[id] ?? { method: 'password', keyPath: '' }
  }

  async SetHostAuthentication(
    id: string,
    authentication: { method: string; keyPath: string },
  ): Promise<void> {
    this.saved[id] = authentication
  }

  async ChooseKeyFile(): Promise<string> {
    return '~/.ssh/id'
  }

  async CheckKeyFile(path: string): Promise<KeyFacts> {
    return { algorithm: path, hasPassphrase: true }
  }
}

test('reads and saves the authentication of one host', async () => {
  const bindings = new FakeKeyAuthBindings()
  const service = createWailsKeyAuthService(bindings)
  expect(await service.read('a')).toEqual({ method: 'password', keyPath: '' })
  await service.save('a', { method: 'key', keyPath: '/keys/id' })
  expect(await service.read('a')).toEqual({ method: 'key', keyPath: '/keys/id' })
  bindings.saved.b = { method: 'other', keyPath: '' }
  expect((await service.read('b')).method).toBe('password')
})

test('chooses a key file and tells what it is', async () => {
  const service = createWailsKeyAuthService(new FakeKeyAuthBindings())
  expect(await service.chooseFile()).toBe('~/.ssh/id')
  expect(await service.checkFile('x')).toEqual({ algorithm: 'x', hasPassphrase: true })
})
