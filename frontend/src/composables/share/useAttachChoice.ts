import { type ComputedRef, computed, type Ref, ref, shallowRef } from 'vue'
import type { ShareService } from '../../services/share/shareService'
import type { TabChoice } from '../../types/share/share'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** Which tab an agent gets if the user approves its request. */
export interface AttachChoice {
  tabs: ComputedRef<TerminalSessionId[]>
  /** What the user picked, which the backend may not know yet. */
  picked: Ref<TerminalSessionId>
  /** Whether the backend has the choice that is on screen. */
  isSettled: ComputedRef<boolean>
  pick(id: TerminalSessionId): Promise<void>
}

/**
 * Lets the user choose the tab in the request of an agent, which is shown in the tab
 * `anchor`. Until the backend knows the choice nothing may be approved, or the agent
 * would get another tab than the one on screen.
 *
 * @example const { tabs, picked, pick } = useAttachChoice(service, props.request.sessionId)
 */
export function useAttachChoice(service: ShareService, anchor: TerminalSessionId): AttachChoice {
  const choice = shallowRef<TabChoice>({ tabs: [], chosen: '' })
  const picked = ref<TerminalSessionId>('')
  let latest = 0

  function logFailure(error: unknown): void {
    console.info(JSON.stringify({ event: 'attach_choice_failed', reason: String(error) }))
  }

  async function pick(id: TerminalSessionId): Promise<void> {
    const asked = ++latest
    picked.value = id
    choice.value = { ...choice.value, chosen: '' }
    try {
      await service.chooseTab(anchor, id)
      if (asked === latest) choice.value = { ...choice.value, chosen: id }
    } catch (error) {
      if (asked === latest) picked.value = ''
      logFailure(error)
    }
  }

  service
    .offeredTabs(anchor)
    .then((offered) => {
      choice.value = offered
      picked.value = offered.chosen
    })
    .catch(logFailure)

  return {
    tabs: computed(() => choice.value.tabs),
    picked,
    isSettled: computed(() => picked.value !== '' && choice.value.chosen === picked.value),
    pick,
  }
}
