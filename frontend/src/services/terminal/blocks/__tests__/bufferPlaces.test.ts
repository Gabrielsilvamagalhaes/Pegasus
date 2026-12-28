import { Terminal } from '@xterm/xterm'
import { expect, test } from 'vitest'
import { BufferPlace, cursorLine, placeOfCursor, watchErasures } from '../bufferPlaces'
import { writeText } from './writeText'

const openTerminal = () =>
  new Terminal({ cols: 10, rows: 4, scrollback: 3, allowProposedApi: true })

test('a place moves with its line, until the scrollback forgets it', async () => {
  const terminal = openTerminal()
  await writeText(terminal, 'a\r\nb')
  const place = placeOfCursor(terminal)
  expect([place?.place.line, place?.column]).toEqual([1, 1])
  await writeText(terminal, '\r\n'.repeat(6))
  expect(place?.place.line).toBe(0)
  await writeText(terminal, '\r\n')
  expect(place?.place.line).toBe(-1)
})

test('a place behind wrapped text is at the start of that, and lives through a resize', async () => {
  const terminal = openTerminal()
  await writeText(terminal, 'a\r\nabcdefghijkl')
  const cursor = placeOfCursor(terminal)
  expect([cursor?.place.line, cursor?.column]).toEqual([1, 12])
  terminal.resize(20, 4)
  expect(cursor?.place.line).toBe(1)
})

test('the alternate screen has no places', async () => {
  const terminal = openTerminal()
  await writeText(terminal, '\x1b[?1049h')
  expect(placeOfCursor(terminal)).toBeNull()
})

test.each([
  ['Ctrl+L', '\x1b[H\x1b[2J', [0, 0]],
  ['the end of the screen', '\x1b[2;1H\x1b[J', [1, 2]],
  ['a reset', '\x1bc', [0, 0]],
  ['the scrollback alone', '\x1b[3J', undefined],
  ['a line', '\x1b[K', undefined],
  ['the alternate screen', '\x1b[?1049h\x1b[2J', undefined],
])('hears of what erases %s', async (_, sequence, expected) => {
  const terminal = openTerminal()
  await writeText(terminal, 'a\r\nb\r\nc')
  const heard: number[][] = []
  const watch = watchErasures(terminal, (line, lostFrom) => heard.push([line, lostFrom]))
  await writeText(terminal, sequence)
  watch.dispose()
  await writeText(terminal, sequence)
  expect(heard).toEqual(expected ? [expected] : [])
})

test.each([
  ['the first line', '\x1b[H\x1b[2J', 0],
  ['a line below others', '\x1b[2;1H\x1b[J', 1],
])('a place survives the erasure of %s', async (_, sequence, line) => {
  const terminal = openTerminal()
  await writeText(terminal, 'a\r\nb\r\nc')
  const places: BufferPlace[] = []
  watchErasures(terminal, (erased) => places.push(BufferPlace.ofErased(terminal, erased)))
  await writeText(terminal, sequence)
  expect(places[0]?.line).toBe(line)
  places[0]?.settle(terminal)
  await writeText(terminal, '\r\n'.repeat(9))
  expect(cursorLine(terminal)).toBe(6)
  expect(places[0]?.line).toBe(-1)
})
