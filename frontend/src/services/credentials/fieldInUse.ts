/** Every element that takes text. The input of a terminal is a textarea. */
export const textFields = 'input, textarea, select, [contenteditable]'

/**
 * Whether a field or a terminal has the focus, even one something just covered.
 *
 * @example if (!isFieldFocused()) secretInput.focus()
 */
export function isFieldFocused(): boolean {
  return !!document.activeElement?.matches(textFields)
}

/**
 * Whether keys pressed now go to a field or a terminal. Nothing may take the
 * focus by itself then. A field that was covered no longer takes keys, so it
 * does not count.
 *
 * @example if (!isFieldInUse()) terminal.focus()
 */
export function isFieldInUse(): boolean {
  return isFieldFocused() && !document.activeElement?.closest('[inert]')
}

/**
 * Whether the focus is in a terminal. Another terminal beside it can take it when the user
 * goes there, which a field never allows.
 *
 * @example if (isTerminalFocused()) nextTerminal.focus()
 */
export function isTerminalFocused(): boolean {
  return !!document.activeElement?.matches('.screen textarea')
}
