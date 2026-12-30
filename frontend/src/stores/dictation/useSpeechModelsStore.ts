import { defineStore } from 'pinia'
import { effectScope } from 'vue'
import { type SpeechModels, useSpeechModels } from '../../composables/dictation/useSpeechModels'
import type { DictationService } from '../../services/dictation/dictationService'

/** One list of speech models for every place that needs it. */
export interface SpeechModelsStore {
  /** Reads the models for the first caller. Later ones share what it follows. */
  modelsOf(service: DictationService): SpeechModels
}

/**
 * The speech models, for the settings and the chat: once one is downloaded in the
 * settings, the chat has its microphone. It lives as long as the window.
 *
 * @example const { inUse } = useSpeechModelsStore().modelsOf(service)
 */
export const useSpeechModelsStore = defineStore('speechModels', (): SpeechModelsStore => {
  // Detached: the component that asks first may leave before the others.
  const scope = effectScope(true)
  let shared: SpeechModels | undefined
  return {
    modelsOf: (service) => {
      shared ??= scope.run(() => useSpeechModels(service))
      if (!shared) throw new Error('speech models: stopped; expected a live window')
      return shared
    },
  }
})
