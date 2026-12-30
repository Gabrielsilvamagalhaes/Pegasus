import type { ChosenFont, FontFamily } from '../../types/fonts/font'

/**
 * The font with those that stand in for what it lacks. The bundled fonts have no icons for
 * prompts, so those of the system come next.
 *
 * @example terminal.options.fontFamily = fontStackOf('Fira Code')
 */
export function fontStackOf(family: FontFamily): string {
  return `"${family}", "JetBrainsMono Nerd Font Mono", "Symbols Nerd Font Mono", "DejaVu Sans Mono", monospace`
}

/**
 * Sets the fonts of styles/base.css, which has the one of Pegasus for the window.
 *
 * @example paintFont(document.documentElement, { family: 'Fira Code', isInWholeWindow: false })
 */
export function paintFont(root: HTMLElement, { family, isInWholeWindow }: ChosenFont): void {
  const stack = fontStackOf(family)
  root.style.setProperty('--font-terminal', stack)
  if (isInWholeWindow) root.style.setProperty('--font-ui', stack)
  else root.style.removeProperty('--font-ui')
}
