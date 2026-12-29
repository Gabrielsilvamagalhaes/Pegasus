import { expect, test } from 'vitest'
import type { CommandMark } from '../../../../types/terminal/commandMark'
import {
  blocksAfterErasure,
  blocksAfterMark,
  blocksAfterNestedLine,
  blocksAtNestedPrompt,
  blocksInScrollback,
  type CommandBlock,
  type CursorPlace,
  hasOutput,
  isFailedBlock,
  lastPlaceLine,
  maxBlocks,
  placesOf,
} from '../commandBlocks'

const at = (line: number, column = 0): CursorPlace => ({ place: { line }, column })
const prompt = (exitCode: number | null = 0): CommandMark => ({
  offset: 0,
  kind: 'prompt',
  exitCode,
  directory: '',
})
const lineStarted: CommandMark = { offset: 0, kind: 'line_started' }
const commandStarted: CommandMark = { offset: 0, kind: 'command_started' }
const commandEnded = (exitCode: number | null): CommandMark => ({
  offset: 0,
  kind: 'command_ended',
  exitCode,
})

function blocksOf(...steps: [CommandMark, CursorPlace | null][]): readonly CommandBlock[] {
  return steps.reduce<readonly CommandBlock[]>(
    (blocks, [mark, cursor]) => blocksAfterMark(blocks, mark, cursor),
    [],
  )
}

/** Each block as "top starter output-end exit code". */
function summaryOf(blocks: readonly CommandBlock[]): string[] {
  return blocks.map(({ top, starter, output, end, exitCode }) => {
    const ending = end ? `${end.place.line}+${end.column}` : 'open'
    return `${top.line} ${starter} ${output?.line ?? 'none'}-${ending} ${exitCode}`
  })
}

test.each<[string, [CommandMark, CursorPlace | null][], string[]]>([
  [
    'a line of the user gets the exit code of the next prompt',
    [
      [prompt(), at(0)],
      [lineStarted, at(1)],
      [prompt(2), at(3)],
    ],
    ['0 user 1-3+0 2', '3 null none-open null'],
  ],
  [
    'a command of the agent has its own exit code',
    [
      [prompt(), at(0)],
      [commandStarted, at(1)],
      [commandEnded(4), at(1)],
      [prompt(0), at(1)],
    ],
    ['0 agent 1-1+0 4', '1 null none-open null'],
  ],
  [
    'one that never told its exit code gets that of the prompt',
    [
      [prompt(), at(0)],
      [commandStarted, at(1)],
      [commandEnded(null), at(1)],
      [prompt(130), at(2)],
    ],
    ['0 agent 1-2+0 130', '2 null none-open null'],
  ],
  [
    'Ctrl+C at an empty prompt ran nothing',
    [
      [prompt(), at(0)],
      [prompt(130), at(1)],
      [prompt(130), at(2)],
    ],
    ['0 null none-1+0 null', '2 null none-open null'],
  ],
  [
    'output without a line end shares its line with the next prompt',
    [
      [prompt(), at(0)],
      [lineStarted, at(1)],
      [prompt(), at(1, 6)],
    ],
    ['0 user 1-1+6 0', '1 null none-open null'],
  ],
  [
    'a prompt drawn again in place is one prompt',
    [
      [prompt(), at(5)],
      [lineStarted, at(5)],
      [prompt(1), at(5)],
    ],
    ['5 null none-open null'],
  ],
  [
    'a block that ends on the alternate screen is dropped',
    [
      [prompt(), at(0)],
      [lineStarted, at(1)],
      [prompt(), null],
    ],
    [],
  ],
  [
    'nothing starts without a prompt',
    [
      [lineStarted, at(1)],
      [commandStarted, at(1)],
      [commandEnded(1), at(1)],
    ],
    [],
  ],
  [
    'a second start changes nothing',
    [
      [prompt(), at(0)],
      [commandStarted, at(1)],
      [lineStarted, at(2)],
    ],
    ['0 agent 1-open null'],
  ],
])('%s', (_, steps, expected) => {
  expect(summaryOf(blocksOf(...steps))).toEqual(expected)
})

test('keeps the newest blocks only', () => {
  let blocks: readonly CommandBlock[] = []
  for (let index = 0; index <= maxBlocks; index++) {
    blocks = blocksAfterMark(blocks, prompt(), at(index * 2))
    blocks = blocksAfterMark(blocks, lineStarted, at(index * 2 + 1))
  }
  expect(blocks).toHaveLength(maxBlocks)
  expect(blocks[0]?.top.line).toBe(2)
})

// The open block goes on from where the text does.
const twoCommandsAndOneOpen: [CommandMark, CursorPlace][] = [
  [prompt(), at(0)],
  [lineStarted, at(1)],
  [prompt(1), at(5)],
  [lineStarted, at(6)],
  [prompt(), at(9)],
  [lineStarted, at(10)],
]

test.each<[string, number, number, string[]]>([
  ['the whole terminal', 0, 0, ['0 user 0-open null']],
  ['from the middle of a block', 7, 7, ['0 user 1-5+0 1', '5 user 6-7+0 0', '7 user 7-open null']],
  ['the output of a block', 6, 6, ['0 user 1-5+0 1', '5 user none-6+0 0', '6 user 6-open null']],
  ['from the top of a block', 5, 6, ['0 user 1-5+0 1', '5 user 5-open null']],
  ['below the open prompt', 9, 10, ['0 user 1-5+0 1', '5 user 6-9+0 0', '9 user 9-open null']],
])('erases %s', (_, home, lostFrom, expected) => {
  const erasure = { home: { line: home }, lostFrom }
  const left = blocksAfterErasure(blocksOf(...twoCommandsAndOneOpen), erasure)
  expect(summaryOf(left)).toEqual(expected)
})

test('drops the blocks that scrolled out of the scrollback', () => {
  const blocks = blocksOf(
    [prompt(), at(-1)],
    [lineStarted, at(-1)],
    [prompt(), at(-1)],
    [lineStarted, at(-1)],
    [prompt(), at(3)],
  )
  expect(blocksInScrollback([])).toEqual([])
  expect(summaryOf(blocksInScrollback(blocks))).toEqual(summaryOf(blocks).slice(-2))
  const cut = blocksInScrollback(blocks)
  expect(blocksInScrollback(cut)).toBe(cut)
})

test('only what ran can fail', () => {
  const [idle, failed, fine] = blocksOf(
    [prompt(), at(0)],
    [prompt(130), at(1)],
    [lineStarted, at(2)],
    [prompt(130), at(3)],
    [lineStarted, at(4)],
    [prompt(0), at(5)],
  ) as [CommandBlock, CommandBlock, CommandBlock]
  expect([idle, failed, fine].map(isFailedBlock)).toEqual([false, true, false])
})

test('has output once it, or the cursor, is behind the start of that', () => {
  const [silent, partial, open] = blocksOf(
    [prompt(), at(0)],
    [lineStarted, at(1)],
    [prompt(), at(1)],
    [lineStarted, at(2)],
    [prompt(), at(2, 3)],
    [lineStarted, at(3)],
  ) as [CommandBlock, CommandBlock, CommandBlock]
  const has = (block: CommandBlock, cursor: CursorPlace) => hasOutput(block, cursor)
  expect([silent, partial, open].map((block) => has(block, at(3)))).toEqual([false, true, false])
  expect([at(3, 1), at(4)].map((cursor) => has(open, cursor))).toEqual([true, true])
  // Enter was pressed, and the terminal is still on the line above the output.
  expect(has(open, at(2, 9))).toBe(false)
})

test('tells which places the blocks depend on', () => {
  expect([lastPlaceLine([]), placesOf([]).size]).toEqual([-1, 0])
  const blocks = blocksOf(...twoCommandsAndOneOpen)
  // The end of a block is the top of the next one.
  expect([lastPlaceLine(blocks), placesOf(blocks).size]).toEqual([10, 6])
})

const nestedLine = (blocks: readonly CommandBlock[], line: number) =>
  blocksAfterNestedLine(blocks, line, (top) => ({ line: top.line + 1 }))

test('splits what runs in a nested shell, without exit codes', () => {
  let blocks = blocksOf([prompt(), at(0)], [lineStarted, at(1)])
  blocks = nestedLine(blocksAtNestedPrompt(blocks, at(1)), 1)
  blocks = nestedLine(blocksAtNestedPrompt(blocks, at(4)), 4)
  blocks = blocksAfterMark(blocks, prompt(1), at(6))
  expect(summaryOf(blocks)).toEqual([
    '0 user 1-1+0 null',
    '1 user 2-4+0 null',
    '4 user 5-6+0 null',
    '6 null none-open null',
  ])
})

test('takes a nested prompt only while a command of the user runs, and once', () => {
  const idle = blocksOf([prompt(), at(0)])
  const ofAgent = blocksOf([prompt(), at(0)], [commandStarted, at(1)])
  const nested = blocksAtNestedPrompt(blocksOf([prompt(), at(0)], [lineStarted, at(1)]), at(1))
  for (const [blocks, cursor] of [
    [[], at(1)],
    [idle, at(1)],
    [ofAgent, at(1)],
    [nested, at(1, 3)],
  ] as const) {
    expect(blocksAtNestedPrompt(blocks, cursor)).toBe(blocks)
  }
  // Ctrl+C draws another one below.
  expect(summaryOf(blocksAtNestedPrompt(nested, at(2)))).toHaveLength(3)
})

test('takes Enter only at a nested prompt', () => {
  const running = blocksOf([prompt(), at(0)], [lineStarted, at(1)])
  expect(nestedLine(running, 1)).toBe(running)
  const nested = blocksAtNestedPrompt(running, at(1))
  expect(nestedLine(nested, 2)).toBe(nested)
})
