import { onScopeDispose, type Ref, ref } from 'vue'
import type { CommandStatusService } from '../../services/commandstatus/commandStatusService'
import type { WaitingCommand } from '../../types/commandstatus/waitingCommand'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * Whether the command of the agent in one session may be waiting for input, also
 * when it fell silent before the tab was drawn.
 *
 * @example const isWaiting = useWaitingCommand(service, props.sessionId)
 */
export function useWaitingCommand(
  service: CommandStatusService,
  sessionId: TerminalSessionId,
): Readonly<Ref<boolean>> {
  const isWaiting = ref(false)
  // A change is newer than a list that was on its way.
  let isKnown = false
  function note(changed: WaitingCommand | undefined): void {
    if (changed?.sessionId !== sessionId) return
    isKnown = true
    isWaiting.value = changed.waiting
  }
  onScopeDispose(service.onChanged(note))
  service
    .listWaiting()
    .then((waiting) => {
      if (!isKnown) note(waiting.find((listed) => listed.sessionId === sessionId))
    })
    .catch((error) => {
      console.info(JSON.stringify({ event: 'waiting_list_failed', reason: String(error) }))
    })
  return isWaiting
}
