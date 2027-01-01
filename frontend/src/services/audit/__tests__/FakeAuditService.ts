import type { AuditEntry, AuditHost, AuditPage } from '../../../types/audit/audit'
import type { AuditService } from '../auditService'

/** An entry of a completed `ls`, with `changes` applied. */
export function auditEntry(changes: Partial<AuditEntry> = {}): AuditEntry {
  return {
    id: 1,
    at: Date.UTC(2026, 11, 27, 12),
    clientId: 'client-a',
    session: [{ text: 'session-a', escaped: false }],
    hostId: 'web',
    hostName: 'web-1',
    parts: [{ text: 'ls', escaped: false }],
    cut: false,
    invalidInput: false,
    shared: false,
    isInput: false,
    isQuery: false,
    databaseName: '',
    decision: 'approved',
    outcome: 'completed',
    exitCode: 0,
    ...changes,
  }
}

/**
 * Pages over `entries`, newest first, `pageSize` at a time. Set `error` to make
 * every call reject.
 */
export class FakeAuditService implements AuditService {
  error: Error | null = null
  readonly asked: [string, number][] = []

  constructor(
    public entries: AuditEntry[] = [],
    public hosts: AuditHost[] = [],
    private readonly pageSize = 50,
  ) {}

  async listEntries(hostId: string, before: number): Promise<AuditPage> {
    this.asked.push([hostId, before])
    if (this.error) throw this.error
    const matching = this.entries.filter(
      (entry) => (!hostId || entry.hostId === hostId) && (!before || entry.id < before),
    )
    return { entries: matching.slice(0, this.pageSize), more: matching.length > this.pageSize }
  }

  async listHosts(): Promise<AuditHost[]> {
    if (this.error) throw this.error
    return this.hosts
  }
}
