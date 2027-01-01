import type { OpenPort, PortScheme, ServerPort } from '../../types/serverports/serverPort'
import type { Bound } from '../bound'
import type { ServerPortsService } from './serverPortsService'

/** The functions of ServerPortsService in internal/app. */
export interface ServerPortsBindings {
  ServerPorts(id: string): PromiseLike<ServerPort[] | null>
  OpenServerPorts(id: string): PromiseLike<Bound<OpenPort>[] | null>
  OpenServerPort(id: string, wanted: ServerPort): PromiseLike<Bound<OpenPort>>
  CloseServerPort(id: string): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface ServerPortsEventSource {
  On(name: 'serverports:changed', listener: () => void): () => void
}

function toScheme(bound: string): PortScheme {
  if (bound === 'http' || bound === 'https' || bound === '') return bound
  throw new Error(`invalid port scheme: ${bound}; expected http, https or nothing`)
}

const toOpenPort = (bound: Bound<OpenPort>): OpenPort => ({
  ...bound,
  scheme: toScheme(bound.scheme),
})

/**
 * Creates the ServerPortsService that talks to the Go backend.
 *
 * @example createWailsServerPortsService(serverPortsBindings, Events)
 */
export function createWailsServerPortsService(
  bindings: ServerPortsBindings,
  events: ServerPortsEventSource,
): ServerPortsService {
  return {
    listening: async (id) => (await bindings.ServerPorts(id)) ?? [],
    opened: async (id) => ((await bindings.OpenServerPorts(id)) ?? []).map(toOpenPort),
    open: async (id, port) => toOpenPort(await bindings.OpenServerPort(id, port)),
    close: async (id) => bindings.CloseServerPort(id),
    onChanged: (listener) => events.On('serverports:changed', () => listener()),
  }
}
