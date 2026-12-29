import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'

/**
 * The commands that the user ran on each saved host, kept on this computer. Every call
 * rejects with an error that `readCallFailure` understands.
 */
export interface CommandHistoryService {
  /** The latest first. */
  list(id: HostId): Promise<string[]>
  /** Resolves to false for a command that is not kept, as one that may hold a secret. */
  remember(id: HostId, command: string): Promise<boolean>
  forget(id: HostId): Promise<void>
}

/**
 * Injects the command history.
 *
 * @example const service = inject(commandHistoryServiceKey, null)
 */
export const commandHistoryServiceKey: InjectionKey<CommandHistoryService> =
  Symbol('CommandHistoryService')
