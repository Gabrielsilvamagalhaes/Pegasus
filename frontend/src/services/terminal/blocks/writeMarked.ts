import type { Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'

/**
 * Writes a chunk in pieces that end at the marks in it. `onMark` runs when the terminal
 * got exactly that far, and `onParsed` when it has all of it.
 *
 * @example writeMarked(terminal, chunk, marks, { onMark: note, onParsed: grantCredit })
 */
export function writeMarked(
  terminal: Pick<Terminal, 'write'>,
  chunk: Uint8Array,
  marks: readonly CommandMark[],
  listeners: { onMark(mark: CommandMark): void; onParsed(): void },
): void {
  let written = 0
  for (const mark of marks) {
    const piece = chunk.subarray(written, mark.offset)
    terminal.write(piece, () => listeners.onMark(mark))
    written += piece.length
  }
  terminal.write(chunk.subarray(written), listeners.onParsed)
}
