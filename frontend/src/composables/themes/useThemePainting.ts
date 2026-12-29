import { type WatchHandle, watch } from 'vue'
import { paintTheme } from '../../services/themes/paintTheme'
import type { ThemeStorage } from '../../services/themes/themeStorage'
import { useThemeStore } from '../../stores/themes/useThemeStore'

/**
 * Paints `root` with the saved theme now, and with each one that the user chooses or edits
 * from then on. Works before a component is mounted, so that the window never shows
 * another theme first.
 *
 * @example useThemePainting(createLocalThemeStorage(localStorage), document.documentElement)
 */
export function useThemePainting(storage: ThemeStorage, root: HTMLElement): WatchHandle {
  const store = useThemeStore()
  store.load(storage)
  return watch(
    () => store.shown,
    (theme) => paintTheme(root, theme),
    { immediate: true },
  )
}
