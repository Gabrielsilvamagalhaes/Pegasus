import type { InjectionKey } from 'vue'
import type { KeyCombination, ShortcutBindings } from '../../types/shortcuts/shortcut'
import { readStoredObject } from '../window/storedObject'
import { shortcutActions } from './defaultShortcuts'

/** Where the shortcuts that the user changed are kept between runs. */
export interface ShortcutStorage {
  /** Only the actions that are not as they come. */
  load(): Partial<ShortcutBindings>
  save(changed: Partial<ShortcutBindings>): void
}

const storageKey = 'pegasus.shortcuts'

function isCombinationList(value: unknown): value is KeyCombination[] {
  return Array.isArray(value) && value.every((entry) => typeof entry === 'string' && entry !== '')
}

/**
 * Keeps the shortcuts in the webview's local storage. They are no secret.
 *
 * @example createLocalShortcutStorage(window.localStorage)
 */
export function createLocalShortcutStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): ShortcutStorage {
  return {
    load: () => {
      const saved = readStoredObject(storage, storageKey)
      const changed: Partial<ShortcutBindings> = {}
      for (const action of shortcutActions) {
        const list = saved[action]
        if (isCombinationList(list)) changed[action] = list
      }
      return changed
    },
    save: (changed) => storage.setItem(storageKey, JSON.stringify(changed)),
  }
}

/**
 * Injects the storage of the shortcuts.
 *
 * @example const storage = injectRequired(shortcutStorageKey)
 */
export const shortcutStorageKey: InjectionKey<ShortcutStorage> = Symbol('ShortcutStorage')
