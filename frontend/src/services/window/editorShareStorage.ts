import type { InjectionKey } from 'vue'
import { createStoredNumber, type StoredNumber } from './storedNumber'

/** Where the share of the editor above the terminal, in percent, is kept between runs. */
export type EditorShareStorage = StoredNumber

/**
 * Keeps the share of the editor in the webview's local storage.
 *
 * @example createLocalEditorShareStorage(window.localStorage)
 */
export function createLocalEditorShareStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): EditorShareStorage {
  return createStoredNumber(storage, 'pegasus.editor.share')
}

/**
 * Injects the storage of the share of the editor.
 *
 * @example const storage = inject(editorShareStorageKey, null)
 */
export const editorShareStorageKey: InjectionKey<EditorShareStorage> = Symbol('EditorShareStorage')
