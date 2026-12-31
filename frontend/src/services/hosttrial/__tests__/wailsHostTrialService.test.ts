import { expect, test } from 'vitest'
import type { HostCandidate } from '../../../types/hosttrial/hostTrial'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import {
  createWailsHostTrialService,
  type HostTrialBindings,
  type SentHostCandidate,
} from '../wailsHostTrialService'

/** Keeps the calls open until they are cancelled or `finish` is called. */
class FakeHostTrialBindings implements HostTrialBindings {
  sent: SentHostCandidate[] = []
  cancelled = 0
  finish: () => void = () => undefined

  TryHost(candidate: SentHostCandidate) {
    this.sent.push(candidate)
    const call = new Promise<void>((resolve) => {
      this.finish = resolve
    })
    const cancel = () => {
      this.cancelled += 1
      this.finish()
    }
    return Object.assign(call, { cancel })
  }
}

const candidate: HostCandidate = {
  id: null,
  address: '203.0.113.7',
  port: 22,
  user: 'deploy',
  authentication: passwordAuthentication,
  password: 'typed',
}

test('sends a host that was not saved with an empty ID', async () => {
  const bindings = new FakeHostTrialBindings()
  const trial = createWailsHostTrialService(bindings).try(candidate, new AbortController().signal)
  bindings.finish()
  await trial
  expect(bindings.sent).toEqual([{ ...candidate, id: '' }])
})

test('stops the call of the backend', async () => {
  const bindings = new FakeHostTrialBindings()
  const stopping = new AbortController()
  const trial = createWailsHostTrialService(bindings).try(candidate, stopping.signal)
  stopping.abort()
  await trial
  expect(bindings.cancelled).toBe(1)
})
