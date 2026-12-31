import { expect, test } from 'vitest'
import type { HeldKey } from '../../../types/keyauth/sshKey'
import {
  createWailsUserAgentService,
  type SigningEventSource,
  type UserAgentBindings,
} from '../wailsUserAgentService'

class FakeUserAgentBindings implements UserAgentBindings {
  keys: HeldKey[] | null = null
  cancelled = 0

  async HeldKeys(): Promise<HeldKey[] | null> {
    return this.keys
  }

  async CancelSigning(): Promise<void> {
    this.cancelled += 1
  }
}

class FakeSigningEvents implements SigningEventSource {
  listener: ((event: { data: { waiting: boolean } }) => void) | null = null

  On(_name: 'useragent:signing', listener: (event: { data: { waiting: boolean } }) => void) {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

test('lists the keys, none for the null of an empty Go slice', async () => {
  const bindings = new FakeUserAgentBindings()
  const service = createWailsUserAgentService(bindings, new FakeSigningEvents())
  expect(await service.heldKeys()).toEqual([])
  bindings.keys = [{ fingerprint: 'F', algorithm: 'ssh-ed25519', bits: 0, name: 'ana' }]
  expect(await service.heldKeys()).toEqual(bindings.keys)
})

test('hears of signatures that wait, and gives up on them', async () => {
  const [bindings, events] = [new FakeUserAgentBindings(), new FakeSigningEvents()]
  const service = createWailsUserAgentService(bindings, events)
  const heard: boolean[] = []
  const stop = service.onSigning((waiting) => heard.push(waiting))
  events.listener?.({ data: { waiting: true } })
  await service.cancelSigning()
  stop()
  expect([heard, bindings.cancelled, events.listener]).toEqual([[true], 1, null])
})
