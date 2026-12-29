import { Terminal } from '@xterm/xterm'
import { expect, test } from 'vitest'
import { outputText } from '../blockOutput'
import { writeText } from './writeText'

/** Prints `text` into 10 columns and copies it from line 0 up to the cursor. */
async function copied(text: string): Promise<string> {
  const terminal = new Terminal({ cols: 10, rows: 5, allowProposedApi: true })
  await writeText(terminal, text)
  const { active } = terminal.buffer
  let line = active.baseY + active.cursorY
  let column = active.cursorX
  while (column > 0 && active.getLine(line)?.isWrapped) {
    line--
    column += terminal.cols
  }
  const output = outputText(terminal.buffer.normal, {
    top: { line: 0 },
    starter: 'user',
    output: { line: 0 },
    end: { place: { line }, column },
    exitCode: 0,
    isNested: false,
  })
  terminal.dispose()
  return output
}

test.each([
  ['whole lines, with their indentation', 'one\r\n\r\n  two\r\n', 'one\n\n  two'],
  ['wrapped lines as one', 'abcdefghijklmno\r\nx\r\n', 'abcdefghijklmno\nx'],
  ['blanks where a line wraps', 'abcdefghi  j\r\n', 'abcdefghi  j'],
  ['a wide character that did not fit', 'abcdefghi漢字\r\n', 'abcdefghi漢字'],
  ['a last line without an end', 'one\r\ntwo', 'one\ntwo'],
  ['a wrapped last line without an end', 'one\r\nabcdefghijkl', 'one\nabcdefghijkl'],
  ['more than the screen holds', 'a\r\nb\r\nc\r\nd\r\ne\r\nf\r\ng\r\n', 'a\nb\nc\nd\ne\nf\ng'],
])('copies %s', async (_, printed, expected) => {
  expect(await copied(printed)).toBe(expected)
})

test('copies nothing from a block that did not end', () => {
  const terminal = new Terminal()
  const top = { line: 0 }
  const rest = { starter: 'user' as const, output: top, end: null, exitCode: null }
  const open = { top, ...rest, isNested: false }
  expect(outputText(terminal.buffer.normal, open)).toBe('')
})
