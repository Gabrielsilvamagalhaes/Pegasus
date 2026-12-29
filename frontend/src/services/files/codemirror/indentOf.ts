/** Enough lines to tell how a file is written. */
const lookedAt = 500

/**
 * What one step of indentation is in a text: a tab, or two, four or eight spaces.
 * Two where nothing is indented.
 *
 * @example indentOf(['server {', '    listen 80;', '}']) // '    '
 */
export function indentOf(lines: Iterable<string>): string {
  let left = lookedAt
  for (const line of lines) {
    if (left-- === 0) break
    if (/^\t+\S/.test(line)) return '\t'
    const spaces = /^( {2}| {4}| {8})\S/.exec(line)?.[1]
    if (spaces) return spaces
  }
  return '  '
}
