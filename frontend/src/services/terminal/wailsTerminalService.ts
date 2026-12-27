import type { PasswordLogin, TerminalEndReason, TerminalSize } from '../../types/terminal/terminal'
import { decodeBase64, encodeBase64 } from './base64'
import type { TerminalService } from './terminalService'

/** The functions Wails generates for TerminalService in internal/app. */
export interface TerminalBindings {
  OpenWithPassword(login: PasswordLogin): PromiseLike<string>
  Write(id: string, typed: string): PromiseLike<void>
  Resize(id: string, size: TerminalSize): PromiseLike<void>
  GrantOutputCredit(id: string, bytes: number): PromiseLike<void>
  Close(id: string): PromiseLike<void>
}

/** Payloads of the events internal/app emits, by event name. */
export interface TerminalEventPayloads {
  'terminal:output': { sessionId: string; chunk: string | null }
  'terminal:ended': { sessionId: string; reason: string }
}

/** The part of the Wails event API this service uses. */
export interface TerminalEventSource {
  On<Name extends keyof TerminalEventPayloads>(
    name: Name,
    listener: (event: { data: TerminalEventPayloads[Name] }) => void,
  ): () => void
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
    openWithPassword: async (login) => bindings.OpenWithPassword(login),
    write: async (id, typed) => bindings.Write(id, encodeBase64(typed)),
    resize: async (id, size) => bindings.Resize(id, size),
    grantOutputCredit: async (id, bytes) => bindings.GrantOutputCredit(id, bytes),
    close: async (id) => bindings.Close(id),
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
