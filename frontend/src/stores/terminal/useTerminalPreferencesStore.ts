import { defineStore } from 'pinia'
import { type ShallowRef, shallowRef } from 'vue'
import {
  defaultTerminalPreferences,
  type TerminalPreferencesStorage,
} from '../../services/terminal/terminalPreferencesStorage'
import type { TerminalPreferences } from '../../types/terminal/terminalPreferences'

/** How every terminal is, as the user chose. */
export interface TerminalPreferencesStore {
  chosen: ShallowRef<TerminalPreferences>
  load(storage: TerminalPreferencesStorage): void
  /** Changes what `wanted` names, in every terminal at once, and remembers it. */
  change(storage: TerminalPreferencesStorage, wanted: Partial<TerminalPreferences>): void
}

/**
 * One set of preferences for every terminal.
 *
 * @example useTerminalPreferencesStore().change(storage, { cursorShape: 'line' })
 */
export const useTerminalPreferencesStore = defineStore(
  'terminalPreferences',
  (): TerminalPreferencesStore => {
    const chosen = shallowRef(defaultTerminalPreferences)
    return {
      chosen,
      load: (storage) => {
        chosen.value = storage.load()
      },
      change: (storage, wanted) => {
        chosen.value = { ...chosen.value, ...wanted }
        storage.save(chosen.value)
      },
    }
  },
)
