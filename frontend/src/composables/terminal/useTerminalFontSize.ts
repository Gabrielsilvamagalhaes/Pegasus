import type { FontSizeStorage } from '../../services/terminal/fontSizeStorage'
import { useFontSizeStore } from '../../stores/terminal/useFontSizeStore'
import type { FontShortcut } from './useTerminalStream'

/** The remembered font size and the ways to change it. */
export interface TerminalFontSize {
  size(): number
  apply(shortcut: FontShortcut): void
}

const steps: Record<Exclude<FontShortcut, 'fontReset'>, number> = {
  fontLarger: 1,
  fontSmaller: -1,
}

/**
 * Ties the font size store to where the size is remembered, which is injected
 * under `fontSizeStorageKey`.
 *
 * @example useTerminalFontSize(injectRequired(fontSizeStorageKey)).apply('fontLarger')
 */
export function useTerminalFontSize(storage: FontSizeStorage): TerminalFontSize {
  const store = useFontSizeStore()
  store.load(storage)
  return {
    size: () => store.size,
    apply: (shortcut) => {
      if (shortcut === 'fontReset') store.reset(storage)
      else store.change(storage, steps[shortcut])
    },
  }
}
