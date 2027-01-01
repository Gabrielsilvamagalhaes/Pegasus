import type { InjectionKey } from 'vue'
import type { LastTabs } from '../../types/lasttabs/lastTab'
import { readStoredObject } from '../window/storedObject'
import { readLastTabs } from './readLastTabs'

/** Where the open tabs are kept between runs, and whether the user wants them back. */
export interface LastTabsStorage {
  load(): LastTabs
  save(tabs: LastTabs): void
  /** On for who never chose. */
  isOn(): boolean
  saveChoice(isOn: boolean): void
  /** Whether the user was already told that their tabs come back. */
  wasExplained(): boolean
  noteExplained(): void
}

const tabsKey = 'pegasus.tabs.last'
const choiceKey = 'pegasus.tabs.reopen'
const explainedKey = 'pegasus.tabs.reopen.explained'

/**
 * Keeps them in the webview's local storage. Passwords and the text of the screen are never
 * part of it: see LastTab.
 *
 * @example createLocalLastTabsStorage(window.localStorage)
 */
export function createLocalLastTabsStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): LastTabsStorage {
  return {
    load: () => readLastTabs(readStoredObject(storage, tabsKey)),
    save: (tabs) => storage.setItem(tabsKey, JSON.stringify(tabs)),
    isOn: () => storage.getItem(choiceKey) !== 'off',
    saveChoice: (isOn) => storage.setItem(choiceKey, isOn ? 'on' : 'off'),
    wasExplained: () => storage.getItem(explainedKey) === 'yes',
    noteExplained: () => storage.setItem(explainedKey, 'yes'),
  }
}

/**
 * Injects the storage of the tabs of the last time.
 *
 * @example const storage = injectRequired(lastTabsStorageKey)
 */
export const lastTabsStorageKey: InjectionKey<LastTabsStorage> = Symbol('LastTabsStorage')
