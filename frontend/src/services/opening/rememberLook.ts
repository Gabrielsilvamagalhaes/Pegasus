/** Read by bootOpening.ts, which can import nothing. */
const storageKey = 'pegasus.look'

/**
 * Keeps what paintTheme and paintWallpaper set on `root`, now and at each change, for the
 * next opening: it shows before there is a theme to ask.
 *
 * @example const stop = rememberLook(document.documentElement, window.localStorage)
 */
export function rememberLook(root: HTMLElement, storage: Pick<Storage, 'setItem'>): () => void {
  function keep(): void {
    const { material, light } = root.dataset
    storage.setItem(storageKey, JSON.stringify({ style: root.style.cssText, material, light }))
  }
  keep()
  const changes = new MutationObserver(keep)
  changes.observe(root, { attributeFilter: ['style', 'data-material', 'data-light'] })
  return () => changes.disconnect()
}
