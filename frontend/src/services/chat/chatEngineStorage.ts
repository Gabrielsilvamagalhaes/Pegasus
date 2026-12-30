import type { InjectionKey } from 'vue'
import type { ChatEngine } from '../../types/chat/chatEngine'
import { readStoredObject } from '../window/storedObject'

/** Where the model and the effort the user chose are kept between runs. */
export interface ChatEngineStorage {
  /** Empty values stand in for what was never saved or cannot be read. */
  load(): ChatEngine
  save(engine: ChatEngine): void
}

const storageKey = 'pegasus.chat.engine'

/**
 * Keeps the model and the effort in the webview's local storage. They are no secret.
 *
 * @example createLocalChatEngineStorage(window.localStorage)
 */
export function createLocalChatEngineStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): ChatEngineStorage {
  return {
    load: () => {
      const { model, effort } = readStoredObject(storage, storageKey)
      return {
        model: typeof model === 'string' ? model : '',
        effort: typeof effort === 'string' ? effort : '',
      }
    },
    save: (engine) => storage.setItem(storageKey, JSON.stringify(engine)),
  }
}

/**
 * Injects the storage of the model and the effort.
 *
 * @example const storage = inject(chatEngineStorageKey, null)
 */
export const chatEngineStorageKey: InjectionKey<ChatEngineStorage> = Symbol('ChatEngineStorage')
