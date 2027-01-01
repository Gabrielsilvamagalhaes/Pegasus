import { Terminal } from '@xterm/xterm'
import { expect, test } from 'vitest'
import { writeText } from '../../blocks/__tests__/writeText'
import { resumeTerminal } from '../resumeTerminal'

const openTerminal = () => new Terminal({ cols: 30, rows: 8, allowProposedApi: true })

function textOf({ buffer: { active } }: Terminal): string[] {
  const rows = Array.from({ length: active.length }, (_, row) => active.getLine(row))
  return rows.map((line) => line?.translateToString(true) ?? '').filter(Boolean)
}

test('keeps the earlier output and writes the note under it', async () => {
  const terminal = openTerminal()
  await writeText(terminal, '$ make\r\nbuilding')
  let cursorAtEnd = -1
  await resumeTerminal(terminal, ['Lost at 14:32.', 'make was cut.'], () => {
    cursorAtEnd = terminal.buffer.active.cursorY
  })
  await writeText(terminal, '$ ')
  expect(textOf(terminal)).toEqual(['$ make', 'building', 'Lost at 14:32.', 'make was cut.', '$ '])
  expect(cursorAtEnd).toBe(2)
})

test('goes under what a program drew below the cursor', async () => {
  const terminal = openTerminal()
  await writeText(terminal, 'pick one\r\n> a\r\n  b\x1b[1A')
  await resumeTerminal(terminal, ['Lost.'], () => {})
  expect(textOf(terminal)).toEqual(['pick one', '> a', '  b', 'Lost.'])
})

test('leaves the screen of a program and what it switched on', async () => {
  const terminal = openTerminal()
  await writeText(
    terminal,
    '$ vim\r\n\x1b[?1049h\x1b[?1000h\x1b[?1006h\x1b[?2004h\x1b[?1h\x1b[?25lfile',
  )
  await resumeTerminal(terminal, ['Lost.'], () => {})
  expect(terminal.buffer.active.type).toBe('normal')
  expect(textOf(terminal)).toEqual(['$ vim', 'Lost.'])
  expect(terminal.modes).toMatchObject({
    mouseTrackingMode: 'none',
    bracketedPasteMode: false,
    applicationCursorKeysMode: false,
  })
})

test('ends a sequence that was cut in two, and lets none of the text be one', async () => {
  const terminal = openTerminal()
  await writeText(terminal, 'a\x1b]0;half a title')
  await resumeTerminal(terminal, ['ran \x1b[2Jx'], () => {})
  expect(textOf(terminal)).toEqual(['a', 'ran  [2Jx'])
})

test('breaks the note between words', async () => {
  const terminal = openTerminal()
  await resumeTerminal(terminal, ['Lost at 14:32, back at 14:36. This is a new session.'], () => {})
  expect(textOf(terminal)).toEqual(['Lost at 14:32, back at 14:36.', 'This is a new session.'])
})
