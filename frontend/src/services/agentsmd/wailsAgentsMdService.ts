import type { AgentsMdFile } from '../../types/agentsmd/agentsMdFile'
import type { AgentsMdService } from './agentsMdService'

/** The functions Wails generates for AgentsMDService in internal/app. */
export interface AgentsMdBindings {
  ReadAgentsMD(id: string): PromiseLike<AgentsMdFile>
  SaveAgentsMD(id: string, text: string, seen: string): PromiseLike<AgentsMdFile>
  ShowAgentsMD(id: string): PromiseLike<void>
}

/**
 * Creates the AgentsMdService that talks to the Go backend.
 *
 * @example createWailsAgentsMdService(agentsMdBindings)
 */
export function createWailsAgentsMdService(bindings: AgentsMdBindings): AgentsMdService {
  return {
    read: async (id) => bindings.ReadAgentsMD(id),
    save: async (id, text, seen) => bindings.SaveAgentsMD(id, text, seen),
    show: async (id) => bindings.ShowAgentsMD(id),
  }
}
