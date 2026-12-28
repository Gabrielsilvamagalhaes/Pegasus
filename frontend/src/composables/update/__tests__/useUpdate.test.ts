import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeUpdateService,
  updateState,
} from '../../../services/update/__tests__/FakeUpdateService'
import { useUpdate } from '../useUpdate'

function scopedUpdate(service: FakeUpdateService) {
  const scope = effectScope()
  const update = scope.run(() => useUpdate(service))
  if (!update) throw new Error('the scope returned nothing')
  return { scope, update }
}

test('follows the backend while the scope lives', async () => {
  const service = new FakeUpdateService()
  const { scope, update } = scopedUpdate(service)
  expect(update.state.value).toBeNull()
  await flushPromises()
  expect(update.state.value?.available).toBe('')
  service.become({ available: '0.2.0' })
  await flushPromises()
  expect(update.state.value?.available).toBe('0.2.0')
  scope.stop()
  expect(service.listening).toBe(0)
})

test('keeps the state of the last question when an older answer comes later', async () => {
  const service = new FakeUpdateService()
  const answers: ((state: ReturnType<typeof updateState>) => void)[] = []
  service.state = () => new Promise((resolve) => answers.push(resolve))
  const { update } = scopedUpdate(service)
  void update.refresh()
  answers[1]?.(updateState({ phase: 'installed' }))
  answers[0]?.(updateState({ phase: 'installing' }))
  await flushPromises()
  expect(update.state.value?.phase).toBe('installed')
})

test('passes on what the user presses, and agrees only to the sessions shown', async () => {
  const service = new FakeUpdateService(updateState({ activeSessions: 2 }))
  const { update } = scopedUpdate(service)
  await flushPromises()
  await update.check()
  await update.install()
  await update.cancelDownload()
  await update.setAutomatic(false)
  service.current = { ...service.current, activeSessions: 3 }
  await update.restart()
  expect(service.calls).toEqual([
    'check',
    'install',
    'cancelDownload',
    'setAutomatic false',
    'restart 2',
  ])
  expect(update.state.value).toMatchObject({ automatic: false, activeSessions: 3 })
})

test('keeps why a call failed until the next one', async () => {
  const service = new FakeUpdateService()
  const { update } = scopedUpdate(service)
  const cause = { code: 'update.more_sessions', detail: 'x', params: { count: '3' } }
  service.failures.restart = new Error('refused', { cause })
  await update.restart()
  expect(update.failure.value).toEqual(cause)
  await update.check()
  expect(update.failure.value).toBeNull()
})

test('a state that cannot be read leaves the last one', async () => {
  const service = new FakeUpdateService()
  const { update } = scopedUpdate(service)
  await flushPromises()
  service.failures.state = new Error('gone')
  await update.refresh()
  expect(update.state.value).toEqual(updateState())
})
