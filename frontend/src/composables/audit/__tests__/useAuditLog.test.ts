import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { auditEntry, FakeAuditService } from '../../../services/audit/__tests__/FakeAuditService'
import { useAuditLog } from '../useAuditLog'

const threeEntries = [
  auditEntry({ id: 3 }),
  auditEntry({ id: 2, hostId: 'db' }),
  auditEntry({ id: 1 }),
]

test('pages towards older entries', async () => {
  const log = useAuditLog(new FakeAuditService(threeEntries, [], 2))
  await flushPromises()
  expect(log.entries.value.map((entry) => entry.id)).toEqual([3, 2])
  expect(log.hasOlder.value).toBe(true)
  await log.loadOlder()
  expect(log.entries.value.map((entry) => entry.id)).toEqual([3, 2, 1])
  expect(log.hasOlder.value).toBe(false)
})

test('starts again from the newest entry of the chosen host', async () => {
  const service = new FakeAuditService(threeEntries)
  const log = useAuditLog(service)
  await log.showHost('db')
  expect(log.entries.value.map((entry) => entry.id)).toEqual([2])
  expect(service.asked.at(-1)).toEqual(['db', 0])
})

test('tells why the log could not be read', async () => {
  const service = new FakeAuditService()
  service.error = new Error('boom')
  const log = useAuditLog(service)
  await flushPromises()
  expect(log.failure.value?.detail).toBe('boom')
  expect(log.loading.value).toBe(false)
})
