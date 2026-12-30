import type { InjectionKey } from 'vue'
import { type DictationPreferences, voiceAnimations } from '../../types/dictation/dictation'
import { readStoredObject } from '../window/storedObject'

/** Where the preferences of the dictation are kept between runs. */
export interface DictationPreferencesStorage {
  /** The usual ones stand in for what was never saved or cannot be read. */
  load(): DictationPreferences
  save(preferences: DictationPreferences): void
}

const storageKey = 'pegasus.dictation.preferences'

/**
 * Keeps the preferences in the webview's local storage. They are no secret. Until one is
 * chosen, the language is the one of the system.
 *
 * @example createLocalDictationPreferencesStorage(window.localStorage, navigator.language)
 */
export function createLocalDictationPreferencesStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
  systemLanguage: string,
): DictationPreferencesStorage {
  return {
    load: () => {
      const { language, animation } = readStoredObject(storage, storageKey)
      return {
        language: typeof language === 'string' ? language : systemLanguage.slice(0, 2),
        animation: voiceAnimations.find((known) => known === animation) ?? 'wave',
      }
    },
    save: (preferences) => storage.setItem(storageKey, JSON.stringify(preferences)),
  }
}

/**
 * Injects the storage of the preferences of the dictation.
 *
 * @example const storage = inject(dictationPreferencesStorageKey, null)
 */
export const dictationPreferencesStorageKey: InjectionKey<DictationPreferencesStorage> = Symbol(
  'DictationPreferencesStorage',
)
