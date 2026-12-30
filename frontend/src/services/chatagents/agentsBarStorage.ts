import type { InjectionKey } from 'vue'
import { type AgentsBarChoice, agentsBarLooks } from '../../types/chatagents/chatAgent'
import { readStoredObject } from '../window/storedObject'

/** What someone has who never chose. */
export const usualAgentsBar: AgentsBarChoice = { look: 'full', isShown: true }

/** Where the look of the agents bar is kept between runs. */
export interface AgentsBarStorage {
  /** The usual bar stands in for what was never saved or cannot be read. */
  load(): AgentsBarChoice
  save(choice: AgentsBarChoice): void
}

const storageKey = 'pegasus.chat.agentsBar'

/**
 * Keeps the look of the agents bar in the webview's local storage.
 *
 * @example createLocalAgentsBarStorage(window.localStorage)
 */
export function createLocalAgentsBarStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): AgentsBarStorage {
  return {
    load: () => {
      const { look, isShown } = readStoredObject(storage, storageKey)
      return {
        look: agentsBarLooks.find((known) => known === look) ?? usualAgentsBar.look,
        isShown: isShown !== false,
      }
    },
    save: (choice) => storage.setItem(storageKey, JSON.stringify(choice)),
  }
}

/**
 * Injects the storage of the agents bar.
 *
 * @example const storage = inject(agentsBarStorageKey, null)
 */
export const agentsBarStorageKey: InjectionKey<AgentsBarStorage> = Symbol('AgentsBarStorage')
