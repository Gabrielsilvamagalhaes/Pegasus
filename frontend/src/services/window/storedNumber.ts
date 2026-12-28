/** A number the user chose, kept between runs. */
export interface StoredNumber {
  /** Null when nothing was saved or what was saved is not a number. */
  load(): number | null
  save(value: number): void
}

/**
 * Keeps a whole number under `key` in the webview's local storage. It is no secret.
 *
 * @example createStoredNumber(window.localStorage, 'pegasus.chat.width')
 */
export function createStoredNumber(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
  key: string,
): StoredNumber {
  return {
    load: () => {
      const saved = Number.parseInt(storage.getItem(key) ?? '', 10)
      return Number.isNaN(saved) ? null : saved
    },
    save: (value) => storage.setItem(key, String(value)),
  }
}
