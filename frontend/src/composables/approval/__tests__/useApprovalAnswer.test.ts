import { expect, test } from 'vitest'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { useApprovalAnswer } from '../useApprovalAnswer'

test('only the first answer is sent', async () => {
  const service = new FakeApprovalService([approvalRequest('ls')])
  const { answer } = useApprovalAnswer(service, 'request-ls')
  await Promise.all([answer(false), answer(true)])
  expect(service.answers).toEqual([{ id: 'request-ls', isApproved: false }])
})

test('an answer that failed can be given again', async () => {
  const service = new FakeApprovalService()
  service.error = new Error('x', { cause: { code: 'approval.not_pending', detail: 'gone' } })
  const { answer, answering, failure } = useApprovalAnswer(service, 'r')
  await answer(true)
  expect(failure.value?.code).toBe('approval.not_pending')
  expect(answering.value).toBe(false)
  service.error = null
  await answer(true)
  expect(failure.value).toBeNull()
  expect(service.answers).toHaveLength(1)
})
