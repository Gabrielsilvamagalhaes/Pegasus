import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope, shallowRef } from 'vue'
import type { CallFailure } from '../../../services/callFailure'
import {
  dockerError,
  FakeDockerService,
} from '../../../services/docker/__tests__/FakeDockerService'
import { useDockerUser } from '../useDockerUser'

const refused: CallFailure = { code: 'docker.no_permission', detail: '', params: {} }

function start(service = new FakeDockerService()) {
  service.allowedUser = 'ops'
  const failure = shallowRef<CallFailure | null>(null)
  let refreshes = 0
  const refresh = () => {
    refreshes += 1
  }
  const scope = effectScope()
  const user = scope.run(() => useDockerUser(service, { sessionId: () => 's', failure, refresh }))
  if (!user) throw new Error('no user: expected the scope to run')
  return { user, failure, service, scope, refreshes: () => refreshes }
}

test('looks for a user only without the permission', async () => {
  const { user, failure } = start()
  failure.value = { ...refused, code: 'docker.not_running' }
  await flushPromises()
  expect(user.offered.value).toBe('')
  failure.value = refused
  await flushPromises()
  expect(user.offered.value).toBe('ops')
  failure.value = null
  await flushPromises()
  expect(user.offered.value).toBe('')
})

test('a late answer and a failed one offer nobody', async () => {
  const { user, failure, service, scope } = start()
  failure.value = refused
  scope.stop()
  await flushPromises()
  expect(user.offered.value).toBe('')
  service.otherUser = () => Promise.reject(dockerError('unknown'))
  const next = start(service)
  next.failure.value = refused
  await flushPromises()
  expect(next.user.offered.value).toBe('')
})

test('reads again after a choice that was kept, and says why one was not', async () => {
  const { user, service, refreshes } = start()
  await user.use('ops')
  expect([service.user, refreshes(), user.refusal.value]).toEqual(['ops', 1, null])
  service.userError = dockerError('unknown')
  await user.use('')
  expect([refreshes(), user.refusal.value?.code]).toEqual([1, 'docker.unknown'])
})
