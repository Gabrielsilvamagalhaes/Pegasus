import type { InjectionKey } from 'vue'
import type { HostCandidate } from '../../types/hosttrial/hostTrial'

/** Logs in to a host that may not be saved, and leaves. */
export interface HostTrialService {
  /**
   * Resolves when the server let the user in. Rejects with an error that
   * `readCallFailure` understands. `signal` stops it.
   */
  try(candidate: HostCandidate, signal: AbortSignal): Promise<void>
}

/**
 * Injects the service that tests a connection.
 *
 * @example const service = injectRequired(hostTrialServiceKey)
 */
export const hostTrialServiceKey: InjectionKey<HostTrialService> = Symbol('HostTrialService')
