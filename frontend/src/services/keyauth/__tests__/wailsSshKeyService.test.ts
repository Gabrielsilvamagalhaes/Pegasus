import { expect, test } from 'vitest'
import type { HostCandidate } from '../../../types/hosttrial/hostTrial'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import type { KeyWish, MadeKey } from '../../../types/keyauth/sshKey'
import type { SentHostCandidate } from '../../hosttrial/wailsHostTrialService'
import { createWailsSshKeyService, type SshKeyBindings } from '../wailsSshKeyService'

const made: MadeKey = {
  path: '~/.ssh/id',
  line: 'ssh-rsa A',
  fingerprint: 'F',
  algorithm: 'ssh-rsa',
}

/** Keeps the install open until it is cancelled. */
class FakeSshKeyBindings implements SshKeyBindings {
  wishes: { kind: string }[] = []
  sent: SentHostCandidate[] = []

  async DefaultComment(): Promise<string> {
    return 'ana@laptop'
  }

  async GenerateKey(wish: { kind: string }): Promise<MadeKey> {
    this.wishes.push(wish)
    return made
  }

  PutKeyOnHost(_path: string, candidate: SentHostCandidate) {
    this.sent.push(candidate)
    let cancel = () => {}
    const call = new Promise<void>((resolve) => {
      cancel = resolve
    })
    return Object.assign(call, { cancel })
  }
}

test('makes a key and names who made it', async () => {
  const bindings = new FakeSshKeyBindings()
  const service = createWailsSshKeyService(bindings)
  const wish: KeyWish = {
    name: 'id',
    kind: 'rsa',
    comment: '',
    passphrase: '',
    keepPassphrase: true,
  }
  expect(await service.defaultComment()).toBe('ana@laptop')
  expect(await service.generate(wish)).toEqual(made)
  expect(bindings.wishes).toEqual([wish])
})

test('puts a key on a host that was not saved, until it is stopped', async () => {
  const bindings = new FakeSshKeyBindings()
  const candidate: HostCandidate = {
    id: null,
    address: '203.0.113.7',
    port: 22,
    user: 'deploy',
    authentication: passwordAuthentication,
    password: 'typed',
  }
  const stopping = new AbortController()
  const install = createWailsSshKeyService(bindings).putOnHost(
    '~/.ssh/id',
    candidate,
    stopping.signal,
  )
  stopping.abort()
  await install
  expect(bindings.sent).toEqual([{ ...candidate, id: '' }])
})
