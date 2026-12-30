import { type ComputedRef, computed, onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DictationService } from '../../services/dictation/dictationService'
import type { DictationState, SpeechModel } from '../../types/dictation/dictation'

/** The speech models as the window shows them. */
export interface SpeechModels {
  /** Null until the backend answered. */
  state: Readonly<ShallowRef<DictationState | null>>
  /** The model that writes speech down, null while there is none. */
  inUse: ComputedRef<SpeechModel | null>
  /** Why the last thing the user pressed failed, or null. */
  failure: Readonly<ShallowRef<CallFailure | null>>
  download(modelId: string): Promise<void>
  cancelDownload(modelId: string): Promise<void>
  remove(modelId: string): Promise<void>
  use(modelId: string): Promise<void>
}

/**
 * Follows the speech models while the scope lives.
 *
 * @example const { state, download } = useSpeechModels(service)
 */
export function useSpeechModels(service: DictationService): SpeechModels {
  const state = shallowRef<DictationState | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  let lastAsked = 0

  /** Answers can overtake each other: only the one to the last question counts. */
  async function refresh(): Promise<void> {
    lastAsked += 1
    const asked = lastAsked
    try {
      const read = await service.state()
      if (asked === lastAsked) state.value = read
    } catch (error) {
      console.info(JSON.stringify({ event: 'dictation_state_unread', reason: String(error) }))
    }
  }
  async function attempt(call: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await call()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
    await refresh()
  }

  onScopeDispose(service.onChanged(() => void refresh()))
  void refresh()
  return {
    state,
    inUse: computed(() => state.value?.models.find(({ isInUse }) => isInUse) ?? null),
    failure,
    download: (modelId) => attempt(() => service.download(modelId)),
    cancelDownload: (modelId) => attempt(() => service.cancelDownload(modelId)),
    remove: (modelId) => attempt(() => service.remove(modelId)),
    use: (modelId) => attempt(() => service.use(modelId)),
  }
}
