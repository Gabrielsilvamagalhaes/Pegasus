import type { InjectionKey } from 'vue'
import type {
  HostKeyEndpoint,
  HostKeyIdentity,
  HostKeyQuestion,
  HostKeyQuestionId,
} from '../../types/hostkey/hostKey'

/**
 * Host key trust on the backend, which asks one question at a time. Every call
 * rejects with an error that `readCallFailure` understands.
 */
export interface HostKeyService {
  /** The question asked before anyone listened, if it is still open. */
  pendingQuestion(): Promise<HostKeyQuestion | null>
  answer(id: HostKeyQuestionId, trusted: boolean): Promise<void>
  findStored(endpoint: HostKeyEndpoint): Promise<HostKeyIdentity | null>
  /** The next connection to the endpoint asks about the key it presents. */
  forget(endpoint: HostKeyEndpoint): Promise<void>
  /** Both return the function that stops listening. */
  onAsked(listener: (question: HostKeyQuestion) => void): () => void
  /** Answered, or nobody waits for the answer anymore. */
  onSettled(listener: (id: HostKeyQuestionId) => void): () => void
}

/**
 * Injects the host key service.
 *
 * @example const service = injectRequired(hostKeyServiceKey)
 */
export const hostKeyServiceKey: InjectionKey<HostKeyService> = Symbol('HostKeyService')
