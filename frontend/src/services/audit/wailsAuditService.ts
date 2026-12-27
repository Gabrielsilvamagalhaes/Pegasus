import type { AuditHost } from '../../types/audit/audit'
import { type AuditEntry, auditDecisions, auditOutcomes } from '../../types/audit/audit'
import type { AuditService } from './auditService'

/** As the backend sends it: the generated types are wider than these unions. */
export type SentAuditEntry = Omit<AuditEntry, 'session' | 'parts' | 'decision' | 'outcome'> & {
  session: AuditEntry['session'] | null
  parts: AuditEntry['parts'] | null
  decision: string
  outcome: string
}

/** The functions of AuditService in internal/app that this service uses. */
export interface AuditBindings {
  ListAuditEntries(
    hostId: string,
    before: number,
  ): PromiseLike<{ entries: SentAuditEntry[] | null; more: boolean }>
  ListAuditHosts(): PromiseLike<AuditHost[] | null>
}

/** A value this version does not know never reads as an approval or a success. */
function readEntry(sent: SentAuditEntry): AuditEntry {
  return {
    ...sent,
    session: sent.session ?? [],
    parts: sent.parts ?? [],
    decision: auditDecisions.find((known) => known === sent.decision) ?? 'undecided',
    outcome: auditOutcomes.find((known) => known === sent.outcome) ?? 'unknown',
  }
}

/**
 * Creates the AuditService that talks to the Go backend.
 *
 * @example createWailsAuditService(auditBindings)
 */
export function createWailsAuditService(bindings: AuditBindings): AuditService {
  return {
    listEntries: async (hostId, before) => {
      const page = await bindings.ListAuditEntries(hostId, before)
      return { entries: (page.entries ?? []).map(readEntry), more: page.more }
    },
    listHosts: async () => (await bindings.ListAuditHosts()) ?? [],
  }
}
