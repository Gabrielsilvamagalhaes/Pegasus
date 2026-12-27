import type { InjectionKey } from 'vue'
import type { Host, HostDetails, HostId } from '../../types/hosts/host'

/**
 * The saved hosts on the backend. Every call rejects with an error that
 * `readCallFailure` understands.
 */
export interface HostService {
  /** Ordered by name. */
  list(): Promise<Host[]>
  create(details: HostDetails): Promise<Host>
  update(id: HostId, details: HostDetails): Promise<Host>
  delete(id: HostId): Promise<void>
}

/**
 * Injects the host service.
 *
 * @example const service = injectRequired(hostServiceKey)
 */
export const hostServiceKey: InjectionKey<HostService> = Symbol('HostService')
