import type { TerminalPreferences } from '../../../types/terminal/terminalPreferences'
import {
  defaultTerminalPreferences,
  type TerminalPreferencesStorage,
} from '../terminalPreferencesStorage'

/** Keeps the preferences in `saved`. */
export class FakeTerminalPreferencesStorage implements TerminalPreferencesStorage {
  saved: TerminalPreferences = defaultTerminalPreferences

  load(): TerminalPreferences {
    return this.saved
  }

  save(preferences: TerminalPreferences): void {
    this.saved = preferences
  }
}
