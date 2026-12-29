import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeApprovalService } from '../../../services/approval/__tests__/FakeApprovalService'
import { useApprovalNotices } from '../useApprovalNotices'

test('shows what is saved, also when a change is not', async () => {
  const service = new FakeApprovalService()
  const { isEnabled, failure, choose } = useApprovalNotices(service)
  expect(isEnabled.value).toBeNull()
  await flushPromises()
  expect(isEnabled.value).toBe(true)
  await choose(false)
  expect([isEnabled.value, service.hasNotices]).toEqual([false, false])
  service.error = new Error('disk full')
  await choose(true)
  expect([isEnabled.value, failure.value?.detail]).toEqual([false, 'disk full'])
})
