import type { Theme } from '../../types/themes/theme'
import { isLightTheme, tonesOf } from './themeTones'

/**
 * Sets the variables of styles/base.css, and the kind of scroll bars and fields that the
 * webview draws by itself.
 *
 * @example paintTheme(document.documentElement, theme)
 */
export function paintTheme(root: HTMLElement, theme: Theme): void {
  for (const [variable, color] of Object.entries(tonesOf(theme))) {
    root.style.setProperty(variable, color)
  }
  const light = isLightTheme(theme) ? 'light' : 'dark'
  root.style.setProperty('color-scheme', light)
  // styles/glass.css has what else a window of glass needs.
  root.dataset.material = theme.material ?? 'plain'
  root.dataset.light = light
  root.style.setProperty('--solid-surface', theme.window.surface)
  root.style.setProperty('--solid-raised', theme.window.raised)
}
