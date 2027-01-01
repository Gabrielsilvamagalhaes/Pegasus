import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ApprovalRequest } from '../../types/approval/approval'
import { coveringChat, useSessionReveal } from './useSessionReveal'

/** What leads from the chat to where a request is answered. */
export interface RequestReveal {
  canReveal(request: ApprovalRequest): boolean
  reveal(request: ApprovalRequest): Promise<void>
}

/**
 * Brings the terminal with a request to the front, or Approvals for a query that no
 * terminal shows.
 *
 * @example const { reveal } = useRequestReveal(); void reveal(request)
 */
export function useRequestReveal(target: Window = window): RequestReveal {
  const session = useSessionReveal(target)
  const tabs = useTabStore()
  const views = useViewTabStore()
  const panel = useChatPanelStore()
  const isInTab = (request: ApprovalRequest) =>
    tabs.tabs.some(({ sessionId, endReason }) => sessionId === request.sessionId && !endReason)
  return {
    canReveal: (request) => !!request.database || session.canReveal(request.sessionId),
    reveal: async (request) => {
      if (!request.database || isInTab(request)) return session.reveal(request.sessionId)
      views.open({ kind: 'approvals' })
      if (target.matchMedia(coveringChat).matches) panel.isOpen = false
    },
  }
}
