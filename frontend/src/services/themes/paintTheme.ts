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
  root.style.setProperty('color-scheme', isLightTheme(theme) ? 'light' : 'dark')
}
