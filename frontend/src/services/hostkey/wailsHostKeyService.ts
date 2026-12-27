import type { HostKeyIdentity, HostKeyQuestion } from '../../types/hostkey/hostKey'
import type { HostKeyService } from './hostKeyService'

/** The functions Wails generates for HostKeyService in internal/app. */
export interface HostKeyBindings {
  PendingHostKeyQuestion(): PromiseLike<HostKeyQuestion | null>
  AnswerHostKeyQuestion(id: string, trusted: boolean): PromiseLike<void>
  FindStoredHostKey(address: string, port: number): PromiseLike<HostKeyIdentity | null>
  ForgetHostKey(address: string, port: number): PromiseLike<void>
}

/** Payloads of the events internal/app emits, by event name. */
export interface HostKeyEventPayloads {
  'hostkey:asked': HostKeyQuestion
  'hostkey:settled': { id: string }
}

/** The part of the Wails event API this service uses. */
export interface HostKeyEventSource {
  On<Name extends keyof HostKeyEventPayloads>(
    name: Name,
    listener: (event: { data: HostKeyEventPayloads[Name] }) => void,
  ): () => void
}

/**
 * Creates the HostKeyService that talks to the Go backend.
 *
 * @example createWailsHostKeyService(hostKeyBindings, Events)
 */
export function createWailsHostKeyService(
  bindings: HostKeyBindings,
  events: HostKeyEventSource,
): HostKeyService {
  return {
    pendingQuestion: async () => bindings.PendingHostKeyQuestion(),
    answer: async (id, trusted) => bindings.AnswerHostKeyQuestion(id, trusted),
    findStored: async ({ address, port }) => bindings.FindStoredHostKey(address, port),
    forget: async ({ address, port }) => bindings.ForgetHostKey(address, port),
    onAsked: (listener) => events.On('hostkey:asked', ({ data }) => listener(data)),
    onSettled: (listener) => events.On('hostkey:settled', ({ data }) => listener(data.id)),
  }
}
