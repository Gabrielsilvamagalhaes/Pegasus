import type { AgentClient } from '../../types/agentclients/agentClient'
import type { AttachQuestion, OfferedTab } from '../../types/share/share'
import type { ShareService } from './shareService'

/** The functions Wails generates for ShareService in internal/app. */
export interface ShareBindings {
  ListShareAgents(id: string): PromiseLike<AgentClient[] | null>
  ShareTab(id: string, agent: string): PromiseLike<void>
  StopSharingTab(id: string): PromiseLike<void>
  OfferedTabs(anchor: string): PromiseLike<{ agent: AgentClient; tabs: OfferedTab[] | null }>
}

/**
 * Creates the ShareService that talks to the Go backend.
 *
 * @example createWailsShareService(shareBindings)
 */
export function createWailsShareService(bindings: ShareBindings): ShareService {
  return {
    listAgents: async (id) => (await bindings.ListShareAgents(id)) ?? [],
    share: async (id, agent) => bindings.ShareTab(id, agent),
    stop: async (id) => bindings.StopSharingTab(id),
    offeredTabs: async (anchor): Promise<AttachQuestion> => {
      const { agent, tabs } = await bindings.OfferedTabs(anchor)
      return { agent, tabs: tabs ?? [] }
    },
  }
}
