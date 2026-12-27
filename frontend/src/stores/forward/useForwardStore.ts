import { defineStore } from 'pinia'
import { type ShallowRef, shallowRef } from 'vue'
import type { ForwardService } from '../../services/forward/forwardService'
import type { ForwardId, ForwardStatus } from '../../types/forward/forward'

/** The state of every forward that is not stopped. */
export interface ForwardStore {
  statuses: ShallowRef<Record<ForwardId, ForwardStatus>>
  apply(status: ForwardStatus): void
  /** Listens to the backend, once, and reads what is already running. */
  follow(service: ForwardService): Promise<void>
}

function withStatus(
  known: Record<ForwardId, ForwardStatus>,
  status: ForwardStatus,
): Record<ForwardId, ForwardStatus> {
  const { [status.forwardId]: _previous, ...others } = known
  return status.state === 'stopped' ? others : { ...others, [status.forwardId]: status }
}

/** A change heard while the snapshot was on its way is newer than the snapshot. */
function follower(apply: ForwardStore['apply']): ForwardStore['follow'] {
  const heard = new Set<ForwardId>()
  let following = false
  return async (service) => {
    if (following) return
    following = true
    service.onChanged((status) => {
      heard.add(status.forwardId)
      apply(status)
    })
    for (const status of await service.statuses()) {
      if (!heard.has(status.forwardId)) apply(status)
    }
  }
}

/**
 * The running forwards. It outlives the host editor, so the state is still
 * there when the editor opens again.
 *
 * @example const store = useForwardStore(); await store.follow(service)
 */
export const useForwardStore = defineStore('forward', (): ForwardStore => {
  const statuses = shallowRef<Record<ForwardId, ForwardStatus>>({})
  const apply = (status: ForwardStatus): void => {
    statuses.value = withStatus(statuses.value, status)
  }
  return { statuses, apply, follow: follower(apply) }
})
