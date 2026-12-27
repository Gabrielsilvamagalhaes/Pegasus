import type { ShareAgent, TabChoice } from '../../types/share/share'
import type { ShareService } from './shareService'

/** The functions Wails generates for ShareService in internal/app. */
export interface ShareBindings {
  ListShareAgents(id: string): PromiseLike<ShareAgent[] | null>
  ShareTab(id: string, agent: string): PromiseLike<void>
  StopSharingTab(id: string): PromiseLike<void>
  OfferedTabs(anchor: string): PromiseLike<{ tabs: string[] | null; chosen: string }>
  ChooseOfferedTab(anchor: string, chosen: string): PromiseLike<void>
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
    offeredTabs: async (anchor): Promise<TabChoice> => {
      const { tabs, chosen } = await bindings.OfferedTabs(anchor)
      return { tabs: tabs ?? [], chosen }
    },
    chooseTab: async (anchor, chosen) => bindings.ChooseOfferedTab(anchor, chosen),
  }
}
