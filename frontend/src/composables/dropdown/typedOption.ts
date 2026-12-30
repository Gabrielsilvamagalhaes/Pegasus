/**
 * The next text after `from` that starts with what was typed, or -1. One letter typed
 * again and again goes through all that start with it.
 *
 * @example typedOption(['staging', 'web-1', 'web-2'], 'w', 1) // 2
 */
export function typedOption(texts: readonly string[], typed: string, from: number): number {
  const wanted = typed.toLowerCase()
  const isOneLetter = [...wanted].every((letter) => letter === wanted[0])
  const start = isOneLetter ? (wanted[0] ?? '') : wanted
  // More letters of a word that already fits stay on it.
  const first = isOneLetter ? from + 1 : Math.max(0, from)
  const order = texts.map((_, step) => (first + step) % texts.length)
  return order.find((index) => texts[index]?.toLowerCase().startsWith(start)) ?? -1
}
