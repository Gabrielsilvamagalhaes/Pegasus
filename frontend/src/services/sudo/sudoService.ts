import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'
import type { SudoPrompt } from '../../types/sudo/sudoPrompt'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * The saved sudo passwords and the terminals where the user has to type one.
 * Passwords only go in: no call returns one. Every call rejects with an error
 * `readCallFailure` understands.
 */
export interface SudoService {
  hasPassword(id: HostId): Promise<boolean>
  savePassword(id: HostId, password: string): Promise<void>
  forgetPassword(id: HostId): Promise<void>
  /** The prompts that wait for the user now. */
  listPrompts(): Promise<SudoPrompt[]>
  /** Told when one appears, changes or is over, with an empty state then. */
  onPromptChanged(listener: (prompt: SudoPrompt) => void): Unsubscribe
}

/**
 * Injects the sudo service.
 *
 * @example const service = injectRequired(sudoServiceKey)
 */
export const sudoServiceKey: InjectionKey<SudoService> = Symbol('SudoService')
