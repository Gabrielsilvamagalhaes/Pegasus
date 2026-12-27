import type { InjectionKey } from 'vue'
import type { AuditHost, AuditPage } from '../../types/audit/audit'

/**
 * What agents did, to read. Every call rejects with an error that
 * `readCallFailure` understands.
 */
export interface AuditService {
  /**
   * A page of the entries of `hostId`, or of every host when it is empty, older
   * than the entry `before`, or the newest ones when it is 0.
   */
  listEntries(hostId: string, before: number): Promise<AuditPage>
  listHosts(): Promise<AuditHost[]>
}

/**
 * Injects the audit service.
 *
 * @example const service = inject(auditServiceKey, null)
 */
export const auditServiceKey: InjectionKey<AuditService> = Symbol('AuditService')
