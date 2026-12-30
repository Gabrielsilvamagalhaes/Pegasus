import type { DictationPreferences } from '../../../types/dictation/dictation'
import type { DictationPreferencesStorage } from '../dictationPreferencesStorage'

/** Keeps the preferences in `saved`. */
export class FakeDictationPreferencesStorage implements DictationPreferencesStorage {
  constructor(public saved: DictationPreferences = { language: 'pt', animation: 'wave' }) {}

  load(): DictationPreferences {
    return this.saved
  }

  save(preferences: DictationPreferences): void {
    this.saved = preferences
  }
}
