import type {
  HostKeyEndpoint,
  HostKeyIdentity,
  HostKeyQuestion,
  HostKeyQuestionId,
} from '../../../types/hostkey/hostKey'
import type { HostKeyService } from '../hostKeyService'

/** Plays the backend: `ask` and `settle` emit. Set `error` to make calls reject. */
export class FakeHostKeyService implements HostKeyService {
  error: Error | null = null
  pending: HostKeyQuestion | null = null
  readonly answers: [HostKeyQuestionId, boolean][] = []
  readonly stored = new Map<string, HostKeyIdentity>()
  private readonly askedListeners = new Set<(question: HostKeyQuestion) => void>()
  private readonly settledListeners = new Set<(id: HostKeyQuestionId) => void>()

  async pendingQuestion(): Promise<HostKeyQuestion | null> {
    this.failIfTold()
    return this.pending
  }

  /** Settles the question, as the backend does once it is answered. */
  async answer(id: HostKeyQuestionId, trusted: boolean): Promise<void> {
    this.failIfTold()
    this.answers.push([id, trusted])
    this.settle(id)
  }

  async findStored(endpoint: HostKeyEndpoint): Promise<HostKeyIdentity | null> {
    this.failIfTold()
    return this.stored.get(this.keyOf(endpoint)) ?? null
  }

  async forget(endpoint: HostKeyEndpoint): Promise<void> {
    this.failIfTold()
    this.stored.delete(this.keyOf(endpoint))
  }

  onAsked(listener: (question: HostKeyQuestion) => void): () => void {
    this.askedListeners.add(listener)
    return () => this.askedListeners.delete(listener)
  }

  onSettled(listener: (id: HostKeyQuestionId) => void): () => void {
    this.settledListeners.add(listener)
    return () => this.settledListeners.delete(listener)
  }

  ask(question: HostKeyQuestion): void {
    for (const listener of this.askedListeners) listener(question)
  }

  settle(id: HostKeyQuestionId): void {
    for (const listener of this.settledListeners) listener(id)
  }

  store(endpoint: HostKeyEndpoint, key: HostKeyIdentity): void {
    this.stored.set(this.keyOf(endpoint), key)
  }

  private keyOf({ address, port }: HostKeyEndpoint): string {
    return `${address}:${port}`
  }

  private failIfTold(): void {
    if (this.error) throw this.error
  }
}

export function webKeyQuestion(id: HostKeyQuestionId = 'q1'): HostKeyQuestion {
  return {
    id,
    address: 'web.example',
    port: 2222,
    algorithm: 'ssh-ed25519',
    fingerprint: `SHA256:${id}`,
  }
}
