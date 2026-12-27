import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'

/**
 * The shell integration switch of each host, kept on the backend. Every call
 * rejects with an error that `readCallFailure` understands.
 */
export interface ShellIntegrationService {
  isOn(id: HostId): Promise<boolean>
  /** Applies to the sessions opened from then on. */
  setOn(id: HostId, isOn: boolean): Promise<void>
}

/**
 * Injects the shell integration service.
 *
 * @example const service = inject(shellIntegrationServiceKey, null)
 */
export const shellIntegrationServiceKey: InjectionKey<ShellIntegrationService> =
  Symbol('ShellIntegrationService')
