import type { LastConnection } from '../../types/hostcards/lastConnection'
import type { LastConnectionService } from './lastConnectionService'

/** The functions of LastConnectionService in internal/app. */
export interface LastConnectionBindings {
  ListLastConnections(): PromiseLike<LastConnection[] | null>
}

/** The part of the Wails event API this service uses. */
export interface LastConnectionEventSource {
  On(name: 'lastconnections:changed', listener: () => void): () => void
}

/**
 * Creates the LastConnectionService that talks to the Go backend.
 *
 * @example createWailsLastConnectionService(lastConnectionBindings, Events)
 */
export function createWailsLastConnectionService(
  bindings: LastConnectionBindings,
  events: LastConnectionEventSource,
): LastConnectionService {
  return {
    list: async () => (await bindings.ListLastConnections()) ?? [],
    onChanged: (listener) => events.On('lastconnections:changed', () => listener()),
  }
}
