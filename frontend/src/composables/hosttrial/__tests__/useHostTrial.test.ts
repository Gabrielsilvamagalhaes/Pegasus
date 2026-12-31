import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeHostTrialService } from '../../../services/hosttrial/__tests__/FakeHostTrialService'
import type { HostCandidate } from '../../../types/hosttrial/hostTrial'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import { type HostTrial, useHostTrial } from '../useHostTrial'

const candidate: HostCandidate = {
  id: null,
  address: '203.0.113.7',
  port: 22,
  user: 'deploy',
  authentication: passwordAuthentication,
  password: 'typed',
}

function trialFixture(read: () => HostCandidate = () => candidate) {
  const service = new FakeHostTrialService()
  const scope = effectScope()
  const trial = scope.run(() => useHostTrial(service, read)) as HostTrial
  return { service, scope, trial }
}

test('says whether the server let the user in', async () => {
  const { service, trial } = trialFixture()
  const started = trial.start()
  expect(trial.state.value).toBe('trying')
  await started
  expect(trial.state.value).toBe('passed')
  service.error = new Error('refused')
  await trial.start()
  expect(trial.state.value).toBe('failed')
  expect(trial.failure.value?.detail).toBe('refused')
})

test('a change of the form stops the test, and its answer is not shown', async () => {
  const { service, trial } = trialFixture()
  const started = trial.start()
  trial.forget()
  await started
  expect(service.signals[0]?.aborted).toBe(true)
  expect(trial.state.value).toBe('untried')
})

test('leaving the form stops the test', async () => {
  const { service, scope, trial } = trialFixture()
  const started = trial.start()
  scope.stop()
  await started
  expect(service.signals[0]?.aborted).toBe(true)
})

test('a form that cannot be tried says why', async () => {
  const { service, trial } = trialFixture(() => {
    throw new Error('invalid port')
  })
  await trial.start()
  expect(trial.failure.value?.detail).toBe('invalid port')
  expect(service.tried).toEqual([])
})
