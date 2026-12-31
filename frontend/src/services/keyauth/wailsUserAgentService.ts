import type { HeldKey } from '../../types/keyauth/sshKey'
import type { UserAgentService } from './userAgentService'

/** The functions of UserAgentService in internal/app. */
export interface UserAgentBindings {
  HeldKeys(): PromiseLike<HeldKey[] | null>
  CancelSigning(): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface SigningEventSource {
  On(
    name: 'useragent:signing',
    listener: (event: { data: { waiting: boolean } }) => void,
  ): () => void
}

/**
 * Creates the UserAgentService that talks to the Go backend.
 *
 * @example createWailsUserAgentService(userAgentBindings, Events)
 */
export function createWailsUserAgentService(
  bindings: UserAgentBindings,
  events: SigningEventSource,
): UserAgentService {
  return {
    heldKeys: async () => (await bindings.HeldKeys()) ?? [],
    cancelSigning: async () => bindings.CancelSigning(),
    onSigning: (listener) => events.On('useragent:signing', ({ data }) => listener(data.waiting)),
  }
}
