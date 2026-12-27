import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ShareService } from '../../services/share/shareService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** The end of the sharing of one tab. */
export interface StopSharing {
  stopping: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  stop(): Promise<void>
}

/**
 * Takes a shared tab from its agent. That it is not shared anymore then comes from
 * the backend, see `useSharedTab`.
 *
 * @example const { stopping, stop } = useStopSharing(service, props.sessionId)
 */
export function useStopSharing(service: ShareService, id: TerminalSessionId): StopSharing {
  const stopping = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  async function stop(): Promise<void> {
    if (stopping.value) return
    stopping.value = true
    failure.value = null
    try {
      await service.stop(id)
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      stopping.value = false
    }
  }
  return { stopping, failure, stop }
}
