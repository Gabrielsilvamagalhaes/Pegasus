import type { InjectionKey } from 'vue'
import { createStoredNumber, type StoredNumber } from './storedNumber'

/** Where the width of the chat, in pixels, is kept between runs. */
export type ChatWidthStorage = StoredNumber

/**
 * Keeps the width of the chat in the webview's local storage.
 *
 * @example createLocalChatWidthStorage(window.localStorage)
 */
export function createLocalChatWidthStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): ChatWidthStorage {
  return createStoredNumber(storage, 'pegasus.chat.width')
}

/**
 * Injects the storage of the width of the chat.
 *
 * @example const storage = inject(chatWidthStorageKey, null)
 */
export const chatWidthStorageKey: InjectionKey<ChatWidthStorage> = Symbol('ChatWidthStorage')
