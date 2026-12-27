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
