import type { KeyFacts } from '../../types/keyauth/authentication'
import type { KeyAuthService } from './keyAuthService'

/** The functions of KeyAuthService in internal/app. */
export interface KeyAuthBindings {
  HostAuthentication(id: string): PromiseLike<{ method: string; keyPath: string }>
  // The method is a plain string here: the generated function takes a TS enum,
  // which a string literal type would not match.
  SetHostAuthentication(
    id: string,
    authentication: { method: string; keyPath: string },
  ): PromiseLike<void>
  ChooseKeyFile(): PromiseLike<string>
  CheckKeyFile(path: string): PromiseLike<KeyFacts>
}

/**
 * Creates the KeyAuthService that talks to the Go backend.
 *
 * @example createWailsKeyAuthService(keyAuthBindings)
 */
export function createWailsKeyAuthService(bindings: KeyAuthBindings): KeyAuthService {
  return {
    read: async (id) => {
      const { method, keyPath } = await bindings.HostAuthentication(id)
      return { method: method === 'key' ? 'key' : 'password', keyPath }
    },
    save: async (id, authentication) => bindings.SetHostAuthentication(id, authentication),
    chooseFile: async () => bindings.ChooseKeyFile(),
    checkFile: async (path) => bindings.CheckKeyFile(path),
  }
}
