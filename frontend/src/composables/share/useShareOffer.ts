import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ShareService } from '../../services/share/shareService'
import type { AgentClient, AgentClientId } from '../../types/agentclients/agentClient'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What the user decides about before a tab is shared. */
export interface ShareOffer {
  /** Null until it is known whether the tab can be shared, and with whom. */
  agents: ShallowRef<AgentClient[] | null>
  /** Empty while there is something to choose. */
  chosen: Ref<AgentClientId>
  canShare: ComputedRef<boolean>
  failure: ShallowRef<CallFailure | null>
  load(): Promise<void>
  /** Resolves to whether the tab is shared now. */
  share(): Promise<boolean>
}

/**
 * Shares one tab with the agent the user chooses. The only agent there is needs no
 * choice, and with more of them none is chosen for the user.
 *
 * @example const { agents, chosen, share } = useShareOffer(service, props.tab.sessionId)
 */
export function useShareOffer(service: ShareService, id: TerminalSessionId): ShareOffer {
  const agents = shallowRef<AgentClient[] | null>(null)
  const chosen = ref<AgentClientId>('')
  const sharing = ref(false)
  const failure = shallowRef<CallFailure | null>(null)

  async function load(): Promise<void> {
    try {
      const listed = await service.listAgents(id)
      agents.value = listed
      const isStillThere = listed.some((agent) => agent.id === chosen.value)
      if (!isStillThere) chosen.value = listed.length === 1 ? (listed[0]?.id ?? '') : ''
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  async function share(): Promise<boolean> {
    if (sharing.value || !chosen.value) return false
    sharing.value = true
    failure.value = null
    try {
      await service.share(id, chosen.value)
      return true
    } catch (error) {
      failure.value = readCallFailure(error)
      // The agent may have left, and another may have come.
      if (failure.value.code === 'share.agent_gone') await load()
      return false
    } finally {
      sharing.value = false
    }
  }

  const canShare = computed(() => chosen.value !== '' && !sharing.value)
  return { agents, chosen, canShare, failure, load, share }
}
