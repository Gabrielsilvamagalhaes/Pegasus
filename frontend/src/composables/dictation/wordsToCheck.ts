/** A word with a digit in it, such as 8080, 10.0.0.5, web-prod-1 or /var/log/2026. */
const wordWithDigit = /[\p{L}\p{N}_./:-]*\p{N}[\p{L}\p{N}_./:-]*/gu

/**
 * Finds the words of a dictated text where one wrong character does harm: ports,
 * addresses and names of servers. Each one is there once, in the order of the text.
 *
 * @example wordsToCheck('Is port 5422 open on web-prod-1?') // ['5422', 'web-prod-1']
 */
export function wordsToCheck(text: string): string[] {
  const words = (text.match(wordWithDigit) ?? []).map((word) => word.replace(/[.:]+$/, ''))
  return [...new Set(words)]
}
