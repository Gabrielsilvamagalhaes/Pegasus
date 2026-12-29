/** A stretch of a line. A marked one stands for a character that would not be seen. */
export interface LinePart {
  text: string
  marked: boolean
}

/** As in shownText.ts, but for the tab, which a line of code is full of. */
const unseen = /(?![ \t])[\p{C}\p{Z}\p{DI}\p{VS}\u2800]/gu

function spelledOut(character: string): string {
  if (character === '\r') return '\\r'
  return `\\u{${(character.codePointAt(0) ?? 0).toString(16)}}`
}

/**
 * Splits a line of a file so that everything in it can be seen: what would not show, or
 * would change how the rest looks, is spelled out.
 *
 * @example lineParts('a\u202Eb') // [a, marked \u{202e}, b]
 */
export function lineParts(line: string): LinePart[] {
  const parts: LinePart[] = []
  let end = 0
  for (const { 0: character, index } of line.matchAll(unseen)) {
    if (index > end) parts.push({ text: line.slice(end, index), marked: false })
    parts.push({ text: spelledOut(character), marked: true })
    end = index + character.length
  }
  if (end < line.length) parts.push({ text: line.slice(end), marked: false })
  return parts
}
