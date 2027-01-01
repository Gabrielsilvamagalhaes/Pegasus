import type { InjectionKey } from 'vue'
import type { ChatPlaceChoice } from '../../stores/chat/useChatStore'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import { readStoredObject } from '../window/storedObject'

/** The tab that was chosen for each agent, by the names the tabs have in this run. */
export type AgentPlaces = ReadonlyMap<ChatAgentNumber, ChatPlaceChoice>

/** Where the tabs of the agents, and whether the chat was on screen, are kept between runs. */
export interface AgentPlacesStorage {
  load(): AgentPlaces
  save(places: AgentPlaces): void
  wasPanelOpen(): boolean
  notePanelOpen(isOpen: boolean): void
}

const storageKey = 'pegasus.chat.places'
const panelKey = 'pegasus.chat.open'

/** What cannot be read is as if nothing was chosen. */
function readChoice(stored: unknown): ChatPlaceChoice | null {
  if (stored === 'none' || stored === 'gone') return stored
  if (typeof stored !== 'object' || stored === null || !('tabId' in stored)) return null
  return typeof stored.tabId === 'string' ? { tabId: stored.tabId } : null
}

/**
 * Keeps the tabs of the agents in the webview's local storage, as the tabs themselves are.
 *
 * @example createLocalAgentPlacesStorage(window.localStorage)
 */
export function createLocalAgentPlacesStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): AgentPlacesStorage {
  return {
    load: () => {
      const places = new Map<ChatAgentNumber, ChatPlaceChoice>()
      for (const [number, stored] of Object.entries(readStoredObject(storage, storageKey))) {
        const choice = readChoice(stored)
        if (choice) places.set(Number(number), choice)
      }
      return places
    },
    save: (places) => storage.setItem(storageKey, JSON.stringify(Object.fromEntries(places))),
    wasPanelOpen: () => storage.getItem(panelKey) === 'yes',
    notePanelOpen: (isOpen) => storage.setItem(panelKey, isOpen ? 'yes' : 'no'),
  }
}

/**
 * Injects the storage of the tabs of the agents.
 *
 * @example const storage = inject(agentPlacesStorageKey, null)
 */
export const agentPlacesStorageKey: InjectionKey<AgentPlacesStorage> = Symbol('AgentPlacesStorage')
