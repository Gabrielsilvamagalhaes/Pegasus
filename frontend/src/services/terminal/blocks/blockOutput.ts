import type { IBuffer, IBufferLine } from '@xterm/xterm'
import type { CommandBlock } from './commandBlocks'

/** The part of an xterm.js buffer this module reads. */
export type TextLines = Pick<IBuffer, 'getLine'>

/** A wide character that does not fit at the end of a row leaves its last cell empty. */
function wrappedText(line: IBufferLine): string {
  const isLastCellEmpty = line.getCell(line.length - 1)?.getChars() === ''
  return line.translateToString(false, 0, line.length - (isLastCellEmpty ? 1 : 0))
}

function wholeLines(buffer: TextLines, from: number, to: number): string[] {
  const lines: string[] = []
  let text = ''
  for (let row = from; row < to; row++) {
    const line = buffer.getLine(row)
    if (!line) break
    if (row + 1 < to && buffer.getLine(row + 1)?.isWrapped) {
      text += wrappedText(line)
      continue
    }
    lines.push(text + line.translateToString(true))
    text = ''
  }
  return lines
}

/**
 * Returns the first `cells` of the line that starts at row `from`.
 *
 * @example const prompt = startOfLine(terminal.buffer.active, place.line, column)
 */
export function startOfLine(buffer: TextLines, from: number, cells: number): string {
  let text = ''
  for (let row = from, left = cells; left > 0; row++) {
    const line = buffer.getLine(row)
    if (!line) break
    text += left > line.length ? wrappedText(line) : line.translateToString(false, 0, left)
    left -= line.length
  }
  return text
}

/**
 * Returns what a finished block printed, as lines: without the breaks and the blanks
 * that only come from the width of the terminal.
 *
 * @example clipboard.write(outputText(terminal.buffer.normal, block))
 */
export function outputText(buffer: TextLines, { output, end }: CommandBlock): string {
  if (!output || !end) return ''
  const lines = wholeLines(buffer, Math.max(0, output.line), end.place.line)
  if (end.column > 0) lines.push(startOfLine(buffer, end.place.line, end.column))
  return lines.join('\n')
}
