import type { HeldKey } from '../../../types/keyauth/sshKey'
import type { UserAgentService } from '../userAgentService'

/** Holds `keys`, or rejects with `error`. `announce` says that a signature waits. */
export class FakeUserAgentService implements UserAgentService {
  error: Error | null = null
  cancelled = 0
  readonly listeners = new Set<(waiting: boolean) => void>()

  constructor(public keys: HeldKey[] = []) {}

  async heldKeys(): Promise<HeldKey[]> {
    if (this.error) throw this.error
    return this.keys
  }

  async cancelSigning(): Promise<void> {
    this.cancelled += 1
  }

  onSigning(listener: (waiting: boolean) => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  announce(waiting: boolean): void {
    for (const listener of this.listeners) listener(waiting)
  }
}
