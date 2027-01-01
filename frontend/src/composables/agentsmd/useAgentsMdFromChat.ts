import { useAgentsMdStore } from '../../stores/agentsmd/useAgentsMdStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { AgentsMdHost } from '../../types/agentsmd/agentsMdFile'
import { coveringChat } from '../chat/useSessionReveal'

/**
 * Opens the AGENTS.md of a host from the chat. In a narrow window the chat lies over the
 * editor, so it closes.
 *
 * @example const openAgentsMd = useAgentsMdFromChat(); openAgentsMd({ id: 'h1', name: 'web-1' })
 */
export function useAgentsMdFromChat(target: Window = window): (host: AgentsMdHost) => void {
  const store = useAgentsMdStore()
  const panel = useChatPanelStore()
  return (host) => {
    store.open(host)
    if (target.matchMedia(coveringChat).matches) panel.isOpen = false
  }
}
