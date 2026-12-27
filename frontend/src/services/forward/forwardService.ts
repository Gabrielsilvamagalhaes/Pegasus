import type { InjectionKey } from 'vue'
import type { Forward, ForwardDetails, ForwardId, ForwardStatus } from '../../types/forward/forward'
import type { HostId } from '../../types/hosts/host'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * The port forwards on the backend. Every call rejects with an error that
 * `readCallFailure` understands.
 */
export interface ForwardService {
  /** Ordered by label. */
  list(hostId: HostId): Promise<Forward[]>
  create(hostId: HostId, details: ForwardDetails): Promise<Forward>
  /** Stops the forward if it runs. */
  update(id: ForwardId, details: ForwardDetails): Promise<Forward>
  delete(id: ForwardId): Promise<void>
  /** Needs a connected session of the host. */
  start(id: ForwardId): Promise<void>
  stop(id: ForwardId): Promise<void>
  /** Every forward that is not stopped. */
  statuses(): Promise<ForwardStatus[]>
  onChanged(listener: (status: ForwardStatus) => void): Unsubscribe
}

/**
 * Injects the forward service.
 *
 * @example const service = injectRequired(forwardServiceKey)
 */
export const forwardServiceKey: InjectionKey<ForwardService> = Symbol('ForwardService')
