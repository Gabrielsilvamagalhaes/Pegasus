import { defineStore } from 'pinia'
import { type Ref, shallowRef } from 'vue'
import type { DictationPreferencesStorage } from '../../services/dictation/dictationPreferencesStorage'
import type { DictationPreferences } from '../../types/dictation/dictation'

/** How dictation is, as the user chose. */
export interface DictationPreferencesStore {
  chosen: Ref<DictationPreferences>
  /** Takes the choices of the last run, and keeps the later ones there. */
  keepIn(storage: DictationPreferencesStorage | null): void
  change(wanted: Partial<DictationPreferences>): void
}

/**
 * The language and the animation of the dictation, for the settings and the chat.
 *
 * @example useDictationPreferencesStore().change({ animation: 'bars' })
 */
export const useDictationPreferencesStore = defineStore(
  'dictationPreferences',
  (): DictationPreferencesStore => {
    const chosen = shallowRef<DictationPreferences>({ language: 'en', animation: 'wave' })
    let kept: DictationPreferencesStorage | null = null
    return {
      chosen,
      keepIn: (storage) => {
        if (kept || !storage) return
        kept = storage
        chosen.value = storage.load()
      },
      change: (wanted) => {
        chosen.value = { ...chosen.value, ...wanted }
        kept?.save(chosen.value)
      },
    }
  },
)
