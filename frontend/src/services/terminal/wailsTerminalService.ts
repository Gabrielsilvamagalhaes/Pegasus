import type {
  LiveSession,
  PasswordLogin,
  TerminalEndReason,
  TerminalSize,
} from '../../types/terminal/terminal'
import { decodeBase64, encodeBase64 } from './base64'
import type { TerminalService } from './terminalService'

/** A registered session as the backend sends it: session.Entry in Go. */
export type BackendSession = Omit<LiveSession, 'opener'> & { opener: string }

/** The functions Wails generates for TerminalService in internal/app. */
export interface TerminalBindings {
  OpenWithPassword(login: PasswordLogin): PromiseLike<string>
  Write(id: string, typed: string): PromiseLike<void>
  Resize(id: string, size: TerminalSize): PromiseLike<void>
  GrantOutputCredit(id: string, bytes: number): PromiseLike<void>
  Close(id: string): PromiseLike<void>
  ListSessions(): PromiseLike<BackendSession[] | null>
}

/** Payloads of the events internal/app emits, by event name. */
export interface TerminalEventPayloads {
  'terminal:output': { sessionId: string; chunk: string | null }
  'terminal:ended': { sessionId: string; reason: string }
  'session:opened': BackendSession
}

/** The part of the Wails event API this service uses. */
export interface TerminalEventSource {
  On<Name extends keyof TerminalEventPayloads>(
    name: Name,
    listener: (event: { data: TerminalEventPayloads[Name] }) => void,
  ): () => void
}

function toLiveSession(sent: BackendSession): LiveSession {
  return { ...sent, opener: sent.opener === 'agent' ? 'agent' : 'user' }
}

type Subscriptions = Pick<TerminalService, 'onOpened' | 'onOutput' | 'onEnded'>

function subscriptionsOf(events: TerminalEventSource): Subscriptions {
  return {
    onOpened: (listener) =>
      events.On('session:opened', ({ data }) => listener(toLiveSession(data))),
    onOutput: (id, listener) =>
      events.On('terminal:output', ({ data }) => {
        if (data.sessionId === id) listener(decodeBase64(data.chunk ?? ''))
      }),
    onEnded: (id, listener) =>
      events.On('terminal:ended', ({ data }) => {
        if (data.sessionId === id) listener(data.reason as TerminalEndReason)
      }),
  }
}

/**
 * Creates the TerminalService that talks to the Go backend.
 *
 * @example createWailsTerminalService(terminalBindings, Events)
 */
export function createWailsTerminalService(
  bindings: TerminalBindings,
  events: TerminalEventSource,
): TerminalService {
  return {
    ...subscriptionsOf(events),
    openWithPassword: async (login) => bindings.OpenWithPassword(login),
    write: async (id, typed) => bindings.Write(id, encodeBase64(typed)),
    resize: async (id, size) => bindings.Resize(id, size),
    grantOutputCredit: async (id, bytes) => bindings.GrantOutputCredit(id, bytes),
    close: async (id) => bindings.Close(id),
    listSessions: async () => ((await bindings.ListSessions()) ?? []).map(toLiveSession),
  }
}
