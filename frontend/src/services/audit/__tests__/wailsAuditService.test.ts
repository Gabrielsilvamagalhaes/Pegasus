import { expect, test } from 'vitest'
import { type AuditBindings, createWailsAuditService } from '../wailsAuditService'
import { auditEntry } from './FakeAuditService'

class FakeAuditBindings implements AuditBindings {
  constructor(
    private readonly entries: Awaited<ReturnType<AuditBindings['ListAuditEntries']>>['entries'],
  ) {}
  async ListAuditEntries() {
    return { entries: this.entries, more: false }
  }
  async ListAuditHosts() {
    return null
  }
}

test('reads an empty log as lists', async () => {
  const service = createWailsAuditService(new FakeAuditBindings(null))
  expect(await service.listEntries('', 0)).toEqual({ entries: [], more: false })
  expect(await service.listHosts()).toEqual([])
})

test('never reads an unknown value as an approval or a success', async () => {
  const sent = { ...auditEntry(), decision: 'later', outcome: 'later', parts: null, session: null }
  const service = createWailsAuditService(new FakeAuditBindings([sent]))
  const [entry] = (await service.listEntries('', 0)).entries
  expect(entry).toMatchObject({ decision: 'undecided', outcome: 'unknown', parts: [], session: [] })
})
