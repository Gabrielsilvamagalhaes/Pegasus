/**
 * Reads the object kept under `key` in the webview's local storage. Anything else that is
 * there, as after a change by hand, counts as nothing.
 *
 * @example readStoredObject(window.localStorage, 'pegasus.shortcuts')
 */
export function readStoredObject(
  storage: Pick<Storage, 'getItem'>,
  key: string,
): Record<string, unknown> {
  try {
    const saved: unknown = JSON.parse(storage.getItem(key) ?? '{}')
    const isObject = typeof saved === 'object' && saved !== null && !Array.isArray(saved)
    return isObject ? { ...saved } : {}
  } catch {
    return {}
  }
}
