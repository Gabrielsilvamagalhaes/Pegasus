import { expect, test } from 'vitest'
import { ref } from 'vue'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { useApprovalAnswer } from '../useApprovalAnswer'

const refused = (code: string) => new Error('x', { cause: { code, detail: 'gone' } })

test('only the first answer is sent', async () => {
  const service = new FakeApprovalService([approvalRequest('ls')])
  const { deny, approveOnce, alwaysAllow } = useApprovalAnswer(service, () => 'request-ls')
  await Promise.all([deny('no'), approveOnce(), alwaysAllow()])
  expect(service.answers).toEqual([{ id: 'request-ls', choice: 'deny', message: 'no' }])
})

test('an answer that failed can be given again', async () => {
  const service = new FakeApprovalService()
  service.error = refused('approval.not_kept')
  const { alwaysAllow, approveOnce, answering, failure } = useApprovalAnswer(service, () => 'r')
  await alwaysAllow()
  expect(failure.value?.code).toBe('approval.not_kept')
  expect(answering.value).toBe(false)
  service.error = null
  await approveOnce()
  expect(failure.value).toBeNull()
  expect(service.answers).toEqual([{ id: 'r', choice: 'once' }])
})

test('a failure is told apart from the request that came after', async () => {
  const service = new FakeApprovalService()
  service.error = refused('approval.left_behind')
  const current = ref<string | null>('first')
  const { alwaysAllow, answering, failure, lateFailure, dismissLateFailure } = useApprovalAnswer(
    service,
    () => current.value,
  )
  const sending = alwaysAllow()
  current.value = 'second'
  await sending
  expect(answering.value).toBe(false)
  expect(failure.value).toBeNull()
  expect(lateFailure.value?.code).toBe('approval.left_behind')
  current.value = null
  expect(lateFailure.value?.code).toBe('approval.left_behind')
  dismissLateFailure()
  expect(lateFailure.value).toBeNull()
})

test('without a request there is nothing to answer', async () => {
  const service = new FakeApprovalService()
  const { approveOnce, answering } = useApprovalAnswer(service, () => null)
  await approveOnce()
  expect(service.answers).toEqual([])
  expect(answering.value).toBe(false)
})
