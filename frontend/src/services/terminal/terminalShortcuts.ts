/** What a key combination asks of the application. */
export type TerminalShortcut = 'copy' | 'paste' | 'fontLarger' | 'fontSmaller' | 'fontReset'

/** The part of a KeyboardEvent that tells shortcuts apart. */
export type ShortcutKeys = Pick<
  KeyboardEvent,
  'key' | 'ctrlKey' | 'shiftKey' | 'altKey' | 'metaKey'
>

const withCtrlShift: Record<string, TerminalShortcut> = {
  c: 'copy',
  v: 'paste',
  '+': 'fontLarger',
}

const withCtrl: Record<string, TerminalShortcut> = {
  insert: 'copy',
  '=': 'fontLarger',
  '+': 'fontLarger',
  '-': 'fontSmaller',
  '0': 'fontReset',
}

/**
 * Reads the shortcut of a key press, or null when the key belongs to the shell.
 * Ctrl+C and Ctrl+V stay with the shell.
 *
 * @example terminalShortcutOf(keyboardEvent) // 'copy' for Ctrl+Shift+C
 */
export function terminalShortcutOf(keys: ShortcutKeys): TerminalShortcut | null {
  if (keys.altKey || keys.metaKey) return null
  const key = keys.key.toLowerCase()
  if (!keys.ctrlKey) return keys.shiftKey && key === 'insert' ? 'paste' : null
  return (keys.shiftKey ? withCtrlShift : withCtrl)[key] ?? null
}
