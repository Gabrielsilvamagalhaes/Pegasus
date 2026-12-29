import type { CommandHistoryService } from './commandHistoryService'

/** What Go sends for commandhistory.Suggestions. */
interface SuggestionsFromGo {
  added: string[] | null
  ran: string[] | null
}

/** The functions Wails generates for CommandHistoryService in internal/app. */
export interface CommandHistoryBindings {
  SuggestedCommands(id: string): PromiseLike<SuggestionsFromGo>
  RememberCommand(id: string, command: string): PromiseLike<boolean>
  AddCommand(id: string, command: string): PromiseLike<void>
  ReplaceCommand(id: string, old: string, command: string): PromiseLike<void>
  RemoveCommand(id: string, command: string): PromiseLike<void>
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
    list: async (id) => {
      const { added, ran } = await bindings.SuggestedCommands(id)
      return { added: added ?? [], ran: ran ?? [] }
    },
    remember: async (id, command) => bindings.RememberCommand(id, command),
    add: async (id, command) => bindings.AddCommand(id, command),
    replace: async (id, old, command) => bindings.ReplaceCommand(id, old, command),
    remove: async (id, command) => bindings.RemoveCommand(id, command),
    forget: async (id) => bindings.ForgetCommands(id),
  }
}
