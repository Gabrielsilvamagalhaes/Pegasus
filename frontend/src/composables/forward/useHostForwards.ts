import { type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ForwardService } from '../../services/forward/forwardService'
import type { ForwardStore } from '../../stores/forward/useForwardStore'
import type { Forward, ForwardDetails, ForwardId } from '../../types/forward/forward'
import type { HostId } from '../../types/hosts/host'

/** The forwards of one host and what the user does with them. */
export interface HostForwards {
  forwards: ShallowRef<Forward[]>
  /** Why the list could not be read or changed. */
  failure: ShallowRef<CallFailure | null>
  load(): Promise<void>
  /** Creates when `id` is null. Rejects so the form can show why. */
  save(id: ForwardId | null, details: ForwardDetails): Promise<void>
  remove(id: ForwardId): Promise<void>
  /** A failed start is shown on the forward itself. */
  start(id: ForwardId): Promise<void>
  stop(id: ForwardId): Promise<void>
}

/** `store` is the part of the forward store a failed start writes to. */
type StatusSink = Pick<ForwardStore, 'apply'>

async function startForward(
  service: ForwardService,
  store: StatusSink,
  id: ForwardId,
): Promise<void> {
  try {
    await service.start(id)
  } catch (error) {
    const { code, params } = readCallFailure(error)
    store.apply({ forwardId: id, state: 'failed', code, params })
  }
}

type ForwardListState = Pick<HostForwards, 'forwards' | 'failure' | 'load'> & {
  /** Runs an action, keeping why it failed. */
  attempt(action: () => Promise<void>): Promise<void>
  /** Reads the list, rejecting on failure. */
  read(): Promise<void>
}

function useForwardList(service: ForwardService, hostId: HostId): ForwardListState {
  const forwards = shallowRef<Forward[]>([])
  const failure = shallowRef<CallFailure | null>(null)
  async function attempt(action: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await action()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  const read = async (): Promise<void> => {
    forwards.value = await service.list(hostId)
  }
  return { forwards, failure, attempt, read, load: () => attempt(read) }
}

/**
 * The forwards of a host, over the service it is given.
 *
 * @example const list = useHostForwards(service, useForwardStore(), host.id); await list.load()
 */
export function useHostForwards(
  service: ForwardService,
  store: StatusSink,
  hostId: HostId,
): HostForwards {
  const { forwards, failure, attempt, read, load } = useForwardList(service, hostId)
  return {
    forwards,
    failure,
    load,
    save: async (id, details) => {
      await (id ? service.update(id, details) : service.create(hostId, details))
      await load()
    },
    remove: (id) => attempt(() => service.delete(id).then(read)),
    start: (id) => startForward(service, store, id),
    stop: (id) => attempt(() => service.stop(id)),
  }
}
