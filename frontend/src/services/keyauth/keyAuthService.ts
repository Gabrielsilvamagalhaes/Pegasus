import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'
import type { HostAuthentication } from '../../types/keyauth/authentication'

/**
 * How each host authenticates, kept on the backend. Every call rejects with an
 * error that `readCallFailure` understands.
 */
export interface KeyAuthService {
  read(id: HostId): Promise<HostAuthentication>
  save(id: HostId, authentication: HostAuthentication): Promise<void>
}

/**
 * Injects the key authentication service.
 *
 * @example const service = injectRequired(keyAuthServiceKey)
 */
export const keyAuthServiceKey: InjectionKey<KeyAuthService> = Symbol('KeyAuthService')
