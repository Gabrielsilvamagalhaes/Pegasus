import { Terminal } from '@xterm/xterm'
import { expect, test } from 'vitest'
import type { CommandMark } from '../../../../types/terminal/commandMark'
import { isCommandRunning } from '../commandBlocks'
import { TrackedBlocks } from '../trackedBlocks'
import { writeText } from './writeText'

const prompt: CommandMark = { offset: 0, kind: 'prompt', exitCode: 0, directory: '' }
const lineStarted: CommandMark = { offset: 0, kind: 'line_started' }

async function trackOneCommand() {
  const terminal = new Terminal({ cols: 10, rows: 4, scrollback: 3, allowProposedApi: true })
  let changes = 0
  const blocks = new TrackedBlocks(terminal, () => changes++)
  blocks.note(prompt)
  await writeText(terminal, '$ ls\r\n')
  blocks.note(lineStarted)
  await writeText(terminal, 'a\r\nb\r\n')
  blocks.note(prompt)
  return { terminal, blocks, changes: () => changes }
}

const linesOf = ({ current }: TrackedBlocks) =>
  current.map(({ top, output, end }) => [top.line, output?.line, end?.place.line])

test('marks where a block starts, its output and its end', async () => {
  const { blocks, changes } = await trackOneCommand()
  expect(linesOf(blocks)).toEqual([
    [0, 1, 3],
    [3, undefined, undefined],
  ])
  expect(changes()).toBe(3)
})

test('forgets what is further up than the scrollback, without a mark', async () => {
  const { terminal, blocks } = await trackOneCommand()
  await writeText(terminal, '\r\n'.repeat(6))
  blocks.tidy()
  expect(linesOf(blocks)).toEqual([[0, undefined, undefined]])
})

test('starts again from the first line after an erasure, until it is disposed', async () => {
  const { terminal, blocks } = await trackOneCommand()
  await writeText(terminal, '\x1b[H\x1b[2J$ ')
  blocks.tidy()
  expect(linesOf(blocks)).toEqual([[0, undefined, undefined]])
  const before = blocks.current
  blocks.dispose()
  await writeText(terminal, '\x1b[H\x1b[2J')
  expect(blocks.current).toBe(before)
})

test('ends what ran when the session was lost, above the prompt of the next one', async () => {
  const { terminal, blocks } = await trackOneCommand()
  await writeText(terminal, '$ x\r\n')
  blocks.note(lineStarted)
  expect(isCommandRunning(blocks.current)).toBe(true)
  blocks.noteLoss()
  expect(isCommandRunning(blocks.current)).toBe(false)
  const lost = blocks.current.at(-1)
  expect([lost?.top.line, lost?.end?.place.line, lost?.exitCode]).toEqual([3, 4, null])
  blocks.note(prompt)
  expect(linesOf(blocks).at(-1)).toEqual([4, undefined, undefined])
})
