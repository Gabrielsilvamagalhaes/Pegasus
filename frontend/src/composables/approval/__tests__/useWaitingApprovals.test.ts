import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { useWaitingApprovals } from '../useWaitingApprovals'

test('holds the requests of every session until they settle', async () => {
  const service = new FakeApprovalService([approvalRequest('a')])
  const scope = effectScope()
  const waiting = scope.run(() => useWaitingApprovals(service))
  await flushPromises()
  service.ask(approvalRequest('b', { sessionId: 'other' }))
  expect(waiting?.value.map(({ id }) => id)).toEqual(['request-a', 'request-b'])
  service.drop('request-a')
  expect(waiting?.value.map(({ id }) => id)).toEqual(['request-b'])
  scope.stop()
  expect(service.listening).toBe(0)
})

test('a request that is told of again takes the place of the first', async () => {
  const service = new FakeApprovalService([approvalRequest('a'), approvalRequest('b')])
  const scope = effectScope()
  const waiting = scope.run(() => useWaitingApprovals(service))
  await flushPromises()
  service.approveEarly('request-a')
  expect(waiting?.value.map(({ id, isApproved }) => [id, isApproved])).toEqual([
    ['request-a', true],
    ['request-b', false],
  ])
  scope.stop()
})
