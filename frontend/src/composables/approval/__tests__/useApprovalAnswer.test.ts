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
  service.error = refused('approval.not_run')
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
  expect(lateFailure.value?.code).toBe('approval.not_run')
  current.value = null
  expect(lateFailure.value?.code).toBe('approval.not_run')
  dismissLateFailure()
  expect(lateFailure.value).toBeNull()
})

// An answer for good is told of only once its command ran, up to a minute later.
test('a late failure changes nothing about the request on screen by then', async () => {
  const service = new FakeApprovalService()
  const current = ref('first')
  const { alwaysAllow, approveOnce, answering, failure, lateFailure } = useApprovalAnswer(
    service,
    () => current.value,
  )
  let failFirst = (_: Error) => {}
  service.answering = new Promise((_, reject) => {
    failFirst = reject
  })
  const first = alwaysAllow()
  current.value = 'second'
  let failSecond = (_: Error) => {}
  service.answering = new Promise((_, reject) => {
    failSecond = reject
  })
  const second = approveOnce()
  failFirst(refused('approval.not_kept'))
  await first
  expect(answering.value).toBe(true)
  expect(lateFailure.value?.code).toBe('approval.not_kept')
  failSecond(refused('approval.unknown'))
  await second
  expect(answering.value).toBe(false)
  expect(failure.value?.code).toBe('approval.unknown')
  expect(lateFailure.value?.code).toBe('approval.not_kept')
})

test('without a request there is nothing to answer', async () => {
  const service = new FakeApprovalService()
  const { approveOnce, answering } = useApprovalAnswer(service, () => null)
  await approveOnce()
  expect(service.answers).toEqual([])
  expect(answering.value).toBe(false)
})

test('a screen is approved as the one that the user read', async () => {
  const service = new FakeApprovalService([approvalRequest('vim', { hasScreen: true })])
  await useApprovalAnswer(service, () => 'request-vim').approveOnce(4)
  expect(service.answers).toEqual([{ id: 'request-vim', choice: 'once', version: 4 }])
})
