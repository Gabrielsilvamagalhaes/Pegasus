import type { KeyWish, MadeKey } from '../../types/keyauth/sshKey'
import type { SentHostCandidate } from '../hosttrial/wailsHostTrialService'
import type { SshKeyService } from './sshKeyService'

/** A call that Wails can stop. */
interface CancellableInstall extends PromiseLike<void> {
  cancel(): void | PromiseLike<void>
}

/** The functions of SSHKeyService in internal/app. */
export interface SshKeyBindings {
  DefaultComment(): PromiseLike<string>
  // The kind is a plain string, as the method of a BoundAuthentication.
  GenerateKey(wish: Omit<KeyWish, 'kind'> & { kind: string }): PromiseLike<MadeKey>
  PutKeyOnHost(path: string, candidate: SentHostCandidate): CancellableInstall
}

/**
 * Creates the SshKeyService that talks to the Go backend.
 *
 * @example createWailsSshKeyService(sshKeyBindings)
 */
export function createWailsSshKeyService(bindings: SshKeyBindings): SshKeyService {
  return {
    defaultComment: async () => bindings.DefaultComment(),
    generate: async (wish) => bindings.GenerateKey(wish),
    putOnHost: async (path, candidate, signal) => {
      const call = bindings.PutKeyOnHost(path, { ...candidate, id: candidate.id ?? '' })
      signal.addEventListener('abort', () => void call.cancel(), { once: true })
      await call
    },
  }
}
