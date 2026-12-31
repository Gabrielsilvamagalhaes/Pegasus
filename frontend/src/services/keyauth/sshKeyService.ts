import type { InjectionKey } from 'vue'
import type { HostCandidate } from '../../types/hosttrial/hostTrial'
import type { KeyWish, MadeKey } from '../../types/keyauth/sshKey'

/**
 * Makes key pairs on this computer and puts them on servers. Every call rejects with
 * an error that `readCallFailure` understands.
 */
export interface SshKeyService {
  /** Who makes the key and where, as ssh-keygen writes it. */
  defaultComment(): Promise<string>
  /** Makes a key in ~/.ssh and never replaces a file. */
  generate(wish: KeyWish): Promise<MadeKey>
  /**
   * Adds the public half of a key made here to the server, and logs in with it to be
   * sure. `signal` stops it. The code `keyauth.install_password` means that Pegasus has
   * no login for the host and needs its password in the candidate.
   */
  putOnHost(path: string, candidate: HostCandidate, signal: AbortSignal): Promise<void>
}

/**
 * Injects the service that makes keys.
 *
 * @example const service = injectRequired(sshKeyServiceKey)
 */
export const sshKeyServiceKey: InjectionKey<SshKeyService> = Symbol('SshKeyService')
