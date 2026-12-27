import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TakeoverService } from '../../services/takeover/takeoverService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** The way back of one terminal to the agent. */
export interface HandBack {
  handingBack: Ref<boolean>
  /** Why the terminal stayed with the user. */
  failure: ShallowRef<CallFailure | null>
  handBack(): Promise<void>
}

/**
 * Hands one terminal back to the agent. Who controls it then comes from the
 * backend, see `useTerminalControl`.
 *
 * @example const { handingBack, handBack } = useHandBack(service, props.tab.sessionId)
 */
export function useHandBack(service: TakeoverService, id: TerminalSessionId): HandBack {
  const handingBack = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  async function handBack(): Promise<void> {
    if (handingBack.value) return
    handingBack.value = true
    failure.value = null
    try {
      await service.handBack(id)
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      handingBack.value = false
    }
  }
  return { handingBack, failure, handBack }
}
