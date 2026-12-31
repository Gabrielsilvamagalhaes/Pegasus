import { expect, test } from 'vitest'
import { type KeyFacts, passwordAuthentication } from '../../../types/keyauth/authentication'
import type { BoundAuthentication } from '../boundAuthentication'
import { createWailsKeyAuthService, type KeyAuthBindings } from '../wailsKeyAuthService'

class FakeKeyAuthBindings implements KeyAuthBindings {
  readonly saved: Record<string, BoundAuthentication> = {}

  async HostAuthentication(id: string): Promise<BoundAuthentication> {
    return this.saved[id] ?? passwordAuthentication
  }

  async SetHostAuthentication(id: string, authentication: BoundAuthentication): Promise<void> {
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
  expect(await service.read('a')).toEqual(passwordAuthentication)
  for (const login of [
    { ...passwordAuthentication, method: 'key' as const, keyPath: '/keys/id' },
    { ...passwordAuthentication, method: 'ssh-agent' as const, agentKey: 'F', agentKeyName: 'a' },
  ]) {
    await service.save('a', login)
    expect(await service.read('a')).toEqual(login)
  }
  bindings.saved.b = { ...passwordAuthentication, method: 'other' }
  expect((await service.read('b')).method).toBe('password')
})

test('chooses a key file and tells what it is', async () => {
  const service = createWailsKeyAuthService(new FakeKeyAuthBindings())
  expect(await service.chooseFile()).toBe('~/.ssh/id')
  expect(await service.checkFile('x')).toEqual({ algorithm: 'x', hasPassphrase: true })
})
