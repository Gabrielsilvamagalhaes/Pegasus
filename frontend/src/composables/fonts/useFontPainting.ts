import { type WatchHandle, watch } from 'vue'
import type { FontStorage } from '../../services/fonts/fontStorage'
import { paintFont } from '../../services/fonts/paintFont'
import { type FontLoader, loadTerminalFont } from '../../services/terminal/loadTerminalFont'
import { useFontStore } from '../../stores/fonts/useFontStore'

/** What `useFontPainting` returns. */
export interface FontPainting {
  /** Fulfilled once the saved font is on `root`. Never rejects. */
  ready: Promise<void>
  painting: WatchHandle
}

/**
 * Sets the saved font on `root`, and each one that the user chooses from then on, once its
 * letters are loaded.
 *
 * @example await useFontPainting(storage, document.documentElement, document.fonts).ready
 */
export function useFontPainting(
  storage: FontStorage,
  root: HTMLElement,
  fonts: FontLoader,
): FontPainting {
  const store = useFontStore()
  store.load(storage)

  async function paint(): Promise<void> {
    const font = store.chosen
    await loadTerminalFont(fonts, font.family)
    // Another one was chosen meanwhile, which has its own turn.
    if (store.chosen !== font) return
    paintFont(root, font)
    store.drawn = font.family
  }

  return { ready: paint(), painting: watch(() => store.chosen, paint) }
}
