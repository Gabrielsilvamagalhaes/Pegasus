import type { Host, HostDetails } from '../../types/hosts/host'
import type { HostService } from './hostService'

/** A host as Wails sends it, where a Go slice may be null. */
export type BoundHost = Omit<Host, 'tags'> & { tags: string[] | null }

/** The functions Wails generates for HostService in internal/app. */
export interface HostBindings {
  ListHosts(): PromiseLike<BoundHost[] | null>
  CreateHost(details: HostDetails): PromiseLike<BoundHost>
  UpdateHost(id: string, details: HostDetails): PromiseLike<BoundHost>
  DeleteHost(id: string): PromiseLike<void>
}

function toHost(bound: BoundHost): Host {
  return { ...bound, tags: bound.tags ?? [] }
}

/**
 * Creates the HostService that talks to the Go backend.
 *
 * @example createWailsHostService(hostBindings)
 */
export function createWailsHostService(bindings: HostBindings): HostService {
  return {
    list: async () => ((await bindings.ListHosts()) ?? []).map(toHost),
    create: async (details) => toHost(await bindings.CreateHost(details)),
    update: async (id, details) => toHost(await bindings.UpdateHost(id, details)),
    delete: async (id) => bindings.DeleteHost(id),
  }
}
