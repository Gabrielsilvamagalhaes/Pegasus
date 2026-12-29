import type { CommandHistoryService } from './commandHistoryService'

/** The functions Wails generates for CommandHistoryService in internal/app. */
export interface CommandHistoryBindings {
  UsedCommands(id: string): PromiseLike<string[] | null>
  RememberCommand(id: string, command: string): PromiseLike<boolean>
  ForgetCommands(id: string): PromiseLike<void>
}

/**
 * Creates the CommandHistoryService that talks to the Go backend.
 *
 * @example createWailsCommandHistoryService(commandHistoryBindings)
 */
export function createWailsCommandHistoryService(
  bindings: CommandHistoryBindings,
): CommandHistoryService {
  return {
    list: async (id) => (await bindings.UsedCommands(id)) ?? [],
    remember: async (id, command) => bindings.RememberCommand(id, command),
    forget: async (id) => bindings.ForgetCommands(id),
  }
}
