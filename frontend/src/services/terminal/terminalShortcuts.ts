import type { ShortcutAction } from '../../types/shortcuts/shortcut'
import type { PressedKeys } from '../shortcuts/keyCombination'

const terminalShortcuts = ['copy', 'paste', 'fontLarger', 'fontSmaller', 'fontReset'] as const

/** What a key combination in a terminal asks of the application. */
export type TerminalShortcut = (typeof terminalShortcuts)[number]

/** Tells the action that the user gave to a key press, or null when it has none. */
export type ReadShortcut = (pressed: PressedKeys) => ShortcutAction | null

/**
 * Picks the shortcuts that a terminal carries out. The keys of all others are not its
 * business, and go to the shell unless the window took them before.
 *
 * @example terminalShortcutOf('copy') // 'copy'
 * @example terminalShortcutOf('saveFile') // null
 */
export function terminalShortcutOf(action: ShortcutAction | null): TerminalShortcut | null {
  return terminalShortcuts.find((shortcut) => shortcut === action) ?? null
}
