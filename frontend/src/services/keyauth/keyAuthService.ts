import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'
import type { HostAuthentication, KeyFacts } from '../../types/keyauth/authentication'

/**
 * How each host authenticates, kept on the backend. Every call rejects with an
 * error that `readCallFailure` understands.
 */
export interface KeyAuthService {
  read(id: HostId): Promise<HostAuthentication>
  save(id: HostId, authentication: HostAuthentication): Promise<void>
  /** Asks for a file with the dialog of the system. Empty when none was chosen. */
  chooseFile(): Promise<string>
  /** Tells what the file at the path is, or rejects with why it cannot be used. */
  checkFile(path: string): Promise<KeyFacts>
}

/**
 * Injects the key authentication service.
 *
 * @example const service = injectRequired(keyAuthServiceKey)
 */
export const keyAuthServiceKey: InjectionKey<KeyAuthService> = Symbol('KeyAuthService')
