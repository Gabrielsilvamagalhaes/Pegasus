import type { InjectionKey } from 'vue'
import type { SuggestedCommands } from '../../types/commandhistory/suggestedCommands'
import type { HostId } from '../../types/hosts/host'

/**
 * The commands that the user ran on each saved host or added to it, kept on this computer. Every call
 * rejects with an error that `readCallFailure` understands.
 */
export interface CommandHistoryService {
  list(id: HostId): Promise<SuggestedCommands>
  /** Resolves to false for a command that is not kept, as one that may hold a secret. */
  remember(id: HostId, command: string): Promise<boolean>
  /** Keeps a command as one of the user, also when it ran before. */
  add(id: HostId, command: string): Promise<void>
  /** Puts `command` in the place of `old`, as one of the user. */
  replace(id: HostId, old: string, command: string): Promise<void>
  remove(id: HostId, command: string): Promise<void>
  /** Leaves those that the user added. */
  forget(id: HostId): Promise<void>
}

/**
 * Injects the command history.
 *
 * @example const service = inject(commandHistoryServiceKey, null)
 */
export const commandHistoryServiceKey: InjectionKey<CommandHistoryService> =
  Symbol('CommandHistoryService')
