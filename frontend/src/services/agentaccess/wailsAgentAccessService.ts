import type { AgentAccessService } from './agentAccessService'

/** The functions of AgentBridgeService in internal/app that this service uses. */
export interface AgentAccessBindings {
  AgentAllowed(id: string): PromiseLike<boolean>
  SetAgentAllowed(id: string, allowed: boolean): PromiseLike<void>
}

/**
 * Creates the AgentAccessService that talks to the Go backend.
 *
 * @example createWailsAgentAccessService(agentBridgeBindings)
 */
export function createWailsAgentAccessService(bindings: AgentAccessBindings): AgentAccessService {
  return {
    isAllowed: async (id) => bindings.AgentAllowed(id),
    setAllowed: async (id, allowed) => bindings.SetAgentAllowed(id, allowed),
  }
}
