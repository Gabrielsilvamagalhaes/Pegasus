import type { InjectionKey } from 'vue'
import { type FileIconStyle, fileIconStyles } from '../../../types/files/fileIcon'

/** What someone has who never chose. */
export const defaultFileIconStyle: FileIconStyle = 'material'

/** Where the choice of file icons is kept between runs. */
export interface FileIconStorage {
  /** The default stands in for what was never saved or cannot be read. */
  load(): FileIconStyle
  save(style: FileIconStyle): void
}

const storageKey = 'pegasus.files.icons'

/**
 * Keeps the choice in the webview's local storage.
 *
 * @example createLocalFileIconStorage(window.localStorage)
 */
export function createLocalFileIconStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): FileIconStorage {
  return {
    load: () => {
      const saved = storage.getItem(storageKey)
      return fileIconStyles.find((style) => style === saved) ?? defaultFileIconStyle
    },
    save: (style) => storage.setItem(storageKey, style),
  }
}

/**
 * Injects the storage of the choice of file icons.
 *
 * @example const storage = injectRequired(fileIconStorageKey)
 */
export const fileIconStorageKey: InjectionKey<FileIconStorage> = Symbol('FileIconStorage')
