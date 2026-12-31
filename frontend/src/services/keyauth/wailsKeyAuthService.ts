import type { KeyFacts } from '../../types/keyauth/authentication'
import { type BoundAuthentication, readAuthentication } from './boundAuthentication'
import type { KeyAuthService } from './keyAuthService'

/** The functions of KeyAuthService in internal/app. */
export interface KeyAuthBindings {
  HostAuthentication(id: string): PromiseLike<BoundAuthentication>
  SetHostAuthentication(id: string, authentication: BoundAuthentication): PromiseLike<void>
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
    read: async (id) => readAuthentication(await bindings.HostAuthentication(id)),
    save: async (id, authentication) => bindings.SetHostAuthentication(id, authentication),
    chooseFile: async () => bindings.ChooseKeyFile(),
    checkFile: async (path) => bindings.CheckKeyFile(path),
  }
}
