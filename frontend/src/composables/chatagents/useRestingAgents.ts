import { type ComputedRef, computed, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import type { ChatAgentsStatus } from '../../types/chatagents/chatAgent'
import { useAgentNames } from './useAgentNames'

/** What is said of agents that wait since Pegasus started. */
export interface RestingAgents {
  title: string
  /** What the button that lets them go on says. */
  goOnText: string
}

/**
 * What to say of the agents that came back with work left, or null when there are none or
 * the user does not want to hear of it now.
 *
 * @example const resting = useRestingAgents(status)
 */
export function useRestingAgents(
  status: Readonly<Ref<ChatAgentsStatus | null>>,
): ComputedRef<RestingAgents | null> {
  const { t } = useI18n()
  const store = useChatAgentsStore()
  const namesOf = useAgentNames()

  return computed(() => {
    if (!status.value?.isResting || store.isRestDismissed) return null
    const { agents, isSeveral } = status.value
    if (!isSeveral) {
      return { title: t('chatagents.rest.one'), goOnText: t('chatagents.rest.goOnOne') }
    }
    const cutOff = agents.filter(({ state }) => state === 'cut_off').map(({ number }) => number)
    const count = cutOff.length
    // With none cut off, what they wrote to each other did not arrive.
    const title = count
      ? t('chatagents.rest.several', { names: namesOf(cutOff) }, count)
      : t('chatagents.rest.letters')
    return { title, goOnText: t('chatagents.rest.goOn', count || 2) }
  })
}
