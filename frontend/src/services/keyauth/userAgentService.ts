import type { InjectionKey } from 'vue'
import type { HeldKey } from '../../types/keyauth/sshKey'

/** The ssh-agent of the user. It is not the agent that works on hosts. */
export interface UserAgentService {
  /** Rejects with the code `keyauth.agent_missing` when no ssh-agent answers. */
  heldKeys(): Promise<HeldKey[]>
  /** Stops the connections that wait for ssh-agent. */
  cancelSigning(): Promise<void>
  /** Hears whether a connection waits for ssh-agent. Returns how to stop listening. */
  onSigning(listener: (waiting: boolean) => void): () => void
}

/**
 * Injects the ssh-agent of the user.
 *
 * @example const service = injectRequired(userAgentServiceKey)
 */
export const userAgentServiceKey: InjectionKey<UserAgentService> = Symbol('UserAgentService')
