import type { InjectionKey } from 'vue'
import { cursorShapes, type TerminalPreferences } from '../../types/terminal/terminalPreferences'
import { readStoredObject } from '../window/storedObject'

/** What someone has who never changed anything. */
export const defaultTerminalPreferences: TerminalPreferences = {
  cursorShape: 'block',
  isCursorBlinking: true,
  copiesSelection: false,
}

/** Where the preferences of the terminal are kept between runs. */
export interface TerminalPreferencesStorage {
  /** The defaults stand in for what was never saved or cannot be read. */
  load(): TerminalPreferences
  save(preferences: TerminalPreferences): void
}

const storageKey = 'pegasus.terminal.preferences'

/**
 * Keeps the preferences in the webview's local storage. They are no secret.
 *
 * @example createLocalTerminalPreferencesStorage(window.localStorage)
 */
export function createLocalTerminalPreferencesStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): TerminalPreferencesStorage {
  const usual = defaultTerminalPreferences
  return {
    load: () => {
      const { cursorShape, isCursorBlinking, copiesSelection } = readStoredObject(
        storage,
        storageKey,
      )
      return {
        cursorShape: cursorShapes.find((shape) => shape === cursorShape) ?? usual.cursorShape,
        isCursorBlinking:
          typeof isCursorBlinking === 'boolean' ? isCursorBlinking : usual.isCursorBlinking,
        copiesSelection:
          typeof copiesSelection === 'boolean' ? copiesSelection : usual.copiesSelection,
      }
    },
    save: (preferences) => storage.setItem(storageKey, JSON.stringify(preferences)),
  }
}

/**
 * Injects the storage of the preferences of the terminal.
 *
 * @example const storage = injectRequired(terminalPreferencesStorageKey)
 */
export const terminalPreferencesStorageKey: InjectionKey<TerminalPreferencesStorage> = Symbol(
  'TerminalPreferencesStorage',
)
