import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeCommandStatusService } from '../../../services/commandstatus/__tests__/FakeCommandStatusService'
import { useWaitingCommand } from '../useWaitingCommand'

const waiting = { sessionId: 'agents', waiting: true }

function follow(service: FakeCommandStatusService) {
  const scope = effectScope()
  const isWaiting = scope.run(() => useWaitingCommand(service, 'agents'))
  if (!isWaiting) throw new Error('scope returned nothing; expected a ref')
  return { scope, isWaiting }
}

test('knows of a command that fell silent before the tab was drawn', async () => {
  const { isWaiting } = follow(new FakeCommandStatusService([waiting]))
  expect(isWaiting.value).toBe(false)
  await flushPromises()
  expect(isWaiting.value).toBe(true)
})

test('hears of its own session only, until its scope ends', () => {
  const service = new FakeCommandStatusService()
  const { scope, isWaiting } = follow(service)
  service.change({ sessionId: 'other', waiting: true })
  expect(isWaiting.value).toBe(false)
  service.change(waiting)
  expect(isWaiting.value).toBe(true)
  scope.stop()
  expect(service.listening).toBe(0)
})

test('a list that was on its way does not undo a change', async () => {
  const service = new FakeCommandStatusService([waiting])
  const { isWaiting } = follow(service)
  service.change({ sessionId: 'agents', waiting: false })
  await flushPromises()
  expect(isWaiting.value).toBe(false)
})

test('a list that cannot be read leaves the changes working', async () => {
  const service = new FakeCommandStatusService()
  service.error = new Error('gone')
  const { isWaiting } = follow(service)
  await flushPromises()
  service.change(waiting)
  expect(isWaiting.value).toBe(true)
})
