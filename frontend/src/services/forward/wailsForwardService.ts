import type {
  Forward,
  ForwardDetails,
  ForwardState,
  ForwardStatus,
} from '../../types/forward/forward'
import type { ForwardService } from './forwardService'

/** A status as Wails sends it, where empty fields are left out. */
export interface BoundForwardStatus {
  forwardId: string
  state: string
  code?: string
  params?: { [name: string]: string | undefined } | null
}

/** The functions Wails generates for ForwardService in internal/app. */
export interface ForwardBindings {
  ListForwards(hostId: string): PromiseLike<Forward[] | null>
  CreateForward(hostId: string, details: ForwardDetails): PromiseLike<Forward>
  UpdateForward(id: string, details: ForwardDetails): PromiseLike<Forward>
  DeleteForward(id: string): PromiseLike<void>
  StartForward(id: string): PromiseLike<void>
  StopForward(id: string): PromiseLike<void>
  ForwardStatuses(): PromiseLike<BoundForwardStatus[] | null>
}

/** The part of the Wails event API this service uses. */
export interface ForwardEventSource {
  On(name: 'forward:changed', listener: (event: { data: BoundForwardStatus }) => void): () => void
}

function toState(bound: string): ForwardState {
  if (bound === 'stopped' || bound === 'active' || bound === 'failed') return bound
  throw new Error(`invalid forward state: ${bound}; expected stopped, active or failed`)
}

function toStatus({ forwardId, state, code, params }: BoundForwardStatus): ForwardStatus {
  const named = Object.entries(params ?? {}).map(([name, value]) => [name, value ?? ''])
  return { forwardId, state: toState(state), code: code ?? '', params: Object.fromEntries(named) }
}

/**
 * Creates the ForwardService that talks to the Go backend.
 *
 * @example createWailsForwardService(forwardBindings, Events)
 */
export function createWailsForwardService(
  bindings: ForwardBindings,
  events: ForwardEventSource,
): ForwardService {
  return {
    list: async (hostId) => (await bindings.ListForwards(hostId)) ?? [],
    create: async (hostId, details) => bindings.CreateForward(hostId, details),
    update: async (id, details) => bindings.UpdateForward(id, details),
    delete: async (id) => bindings.DeleteForward(id),
    start: async (id) => bindings.StartForward(id),
    stop: async (id) => bindings.StopForward(id),
    statuses: async () => ((await bindings.ForwardStatuses()) ?? []).map(toStatus),
    onChanged: (listener) => events.On('forward:changed', ({ data }) => listener(toStatus(data))),
  }
}
