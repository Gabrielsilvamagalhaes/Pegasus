import { expect, test } from 'vitest'
import type { CommandBlock } from '../commandBlocks'
import { shownBlocks } from '../shownBlocks'

const block = (top: number, end: number | null): CommandBlock => ({
  top: { line: top },
  starter: 'user',
  output: null,
  end: end === null ? null : { place: { line: end }, column: 0 },
  exitCode: null,
  isNested: false,
})
const blocks = [block(-1, 4), block(4, 30), block(30, 32), block(32, null)]

test.each([
  ['the first one is cut by the scrollback', 0, 10, 34, ['0+4 cut=false', '4+6 cut=false']],
  ['one fills the screen', 10, 10, 34, ['0+10 cut=true']],
  [
    'the last one ends at the cursor',
    25,
    10,
    34,
    ['0+5 cut=true', '5+2 cut=false', '7+2 cut=false'],
  ],
])('%s', (_, firstLine, rows, usedLines, expected) => {
  const shown = shownBlocks(blocks, { firstLine, rows, usedLines })
  expect(shown.map(({ row, rows, isCut }) => `${row}+${rows} cut=${isCut}`)).toEqual(expected)
})

test('leaves out a block whose line is gone', () => {
  const shown = shownBlocks([block(0, 2), block(-1, 5), block(5, null)], {
    firstLine: 0,
    rows: 10,
    usedLines: 6,
  })
  expect(shown.map(({ row }) => row)).toEqual([0, 5])
})
