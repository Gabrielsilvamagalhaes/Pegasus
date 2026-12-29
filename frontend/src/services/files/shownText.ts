/**
 * Controls, line ends, bidirectional marks, spaces other than the common one and
 * characters that take no room. \u2800 is a symbol to Unicode and looks like a space. The
 * same characters are replaced in the folder of the terminal, see isVisible in
 * internal/session.
 */
const unseen = /(?! )[\p{C}\p{Z}\p{DI}\p{VS}\u2800]/gu

/**
 * Returns text of the server in a form that is safe to show: what would not be seen, or
 * would change how the rest looks, becomes \uFFFD. Never build a path from it.
 *
 * @example shownText('invoice\u202Efdp.exe') // 'invoice\uFFFDfdp.exe'
 */
export function shownText(text: string): string {
  return text.replace(unseen, '\uFFFD')
}

/**
 * Whether a text is shown as it is, so that what is shown can be used as a path.
 *
 * @example if (isShownWhole(directory)) await setRoot(directory)
 */
export function isShownWhole(text: string): boolean {
  return shownText(text) === text && !text.includes('\uFFFD')
}
