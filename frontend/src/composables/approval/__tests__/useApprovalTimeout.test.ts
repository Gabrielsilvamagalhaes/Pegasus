import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeApprovalService } from '../../../services/approval/__tests__/FakeApprovalService'
import { useApprovalTimeout } from '../useApprovalTimeout'

test('shows what is saved, also after a change that failed', async () => {
  const service = new FakeApprovalService()
  const { timeout, failure, choose } = useApprovalTimeout(service)
  await flushPromises()
  expect(timeout.value?.minutes).toBe(5)
  await choose(10)
  expect(timeout.value?.minutes).toBe(10)
  service.error = new Error('x', { cause: { code: 'approval.timeout_storage', detail: 'full' } })
  await choose(30)
  expect(timeout.value?.minutes).toBe(10)
  expect(failure.value?.code).toBe('approval.timeout_storage')
})
