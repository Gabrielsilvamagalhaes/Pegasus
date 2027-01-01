import type { CommandMark } from '../../../types/terminal/commandMark'

/** A line of the terminal that moves with its text. `line` is -1 once it is gone. */
export interface LinePlace {
  readonly line: number
}

/** Where the cursor is: `column` cells into the text that starts at `place`. */
export interface CursorPlace {
  readonly place: LinePlace
  readonly column: number
}

/** Who started what runs in a block. */
export type BlockStarter = 'user' | 'agent'

/** A prompt, with the command entered at it and what that printed. */
export interface CommandBlock {
  readonly top: LinePlace
  /** Null while nothing ran at the prompt. */
  readonly starter: BlockStarter | null
  /** Where the output starts. */
  readonly output: LinePlace | null
  /** The next prompt, which can start behind output without a line end. */
  readonly end: CursorPlace | null
  readonly exitCode: number | null
  /**
   * Whether it is in a shell that one of the commands started, as `sudo -i` does. That one
   * sends no marks, so its blocks come from what is on screen, and have no exit code.
   */
  readonly isNested: boolean
}

/**
 * Every block costs xterm.js time for each line printed: 3000 lines took 4 ms without
 * blocks, 18 ms with 500 and 997 ms with 3000.
 */
export const maxBlocks = 500

function openBlockOf(blocks: readonly CommandBlock[]): CommandBlock | null {
  const last = blocks.at(-1)
  return last && !last.end ? last : null
}

/**
 * Of several prompts in a row at which nothing ran, the first one stays, so that they
 * are no part of the output above.
 */
function closeBlock(
  block: CommandBlock,
  previous: CommandBlock | undefined,
  exitCode: number | null,
  cursor: CursorPlace,
): readonly CommandBlock[] {
  const isEmpty = block.top.line >= cursor.place.line && cursor.column === 0
  if (isEmpty || (!block.starter && previous && !previous.starter)) return []
  if (!block.starter || block.isNested) return [{ ...block, end: cursor }]
  return [{ ...block, end: cursor, exitCode: block.exitCode ?? exitCode }]
}

function blocksAtPrompt(
  blocks: readonly CommandBlock[],
  exitCode: number | null,
  cursor: CursorPlace | null,
  isNested = false,
): readonly CommandBlock[] {
  const open = openBlockOf(blocks)
  const before = open ? blocks.slice(0, -1) : blocks
  // The prompt is on the alternate screen: where the block ends cannot be told.
  if (!cursor) return before
  const closed = open ? closeBlock(open, before.at(-1), exitCode, cursor) : []
  const next: CommandBlock = {
    top: cursor.place,
    starter: null,
    output: null,
    end: null,
    exitCode: null,
    isNested,
  }
  return [...before, ...closed, next].slice(-maxBlocks)
}

function changeOpenBlock(
  blocks: readonly CommandBlock[],
  change: Partial<CommandBlock>,
): readonly CommandBlock[] {
  const open = openBlockOf(blocks)
  return open ? [...blocks.slice(0, -1), { ...open, ...change }] : blocks
}

/**
 * Returns the blocks after one more mark. `cursor` is where the terminal was when it got
 * there, and null on the alternate screen, which has no blocks.
 *
 * @example blocks = blocksAfterMark(blocks, { offset: 0, kind: 'line_started' }, cursor)
 */
export function blocksAfterMark(
  blocks: readonly CommandBlock[],
  mark: CommandMark,
  cursor: CursorPlace | null,
): readonly CommandBlock[] {
  if (mark.kind === 'prompt') return blocksAtPrompt(blocks, mark.exitCode, cursor)
  if (mark.kind === 'command_ended') return changeOpenBlock(blocks, { exitCode: mark.exitCode })
  if (!cursor || openBlockOf(blocks)?.starter) return blocks
  const starter = mark.kind === 'command_started' ? 'agent' : 'user'
  return changeOpenBlock(blocks, { starter, output: cursor.place })
}

/**
 * Returns the blocks after the session was lost with the cursor on the free line below its
 * output. What ran has no exit code, and the next prompt starts a block of its own.
 *
 * @example blocks = blocksAfterLoss(blocks, cursor)
 */
export function blocksAfterLoss(
  blocks: readonly CommandBlock[],
  cursor: CursorPlace,
): readonly CommandBlock[] {
  const open = openBlockOf(blocks)
  if (!open) return blocks
  const before = blocks.slice(0, -1)
  return [...before, ...closeBlock(open, before.at(-1), null, cursor)]
}

/**
 * Tells whether a command still runs: of the user, of the agent, or one that started a
 * shell of its own.
 *
 * @example if (isCommandRunning(blocks)) warn()
 */
export function isCommandRunning(blocks: readonly CommandBlock[]): boolean {
  const open = openBlockOf(blocks)
  return !!open && (open.starter !== null || open.isNested)
}

/**
 * Returns the blocks after a shell that a command started drew a prompt at `cursor`. It
 * ends the block of that command, or the one before it in the same shell.
 *
 * @example blocks = blocksAtNestedPrompt(blocks, cursor)
 */
export function blocksAtNestedPrompt(
  blocks: readonly CommandBlock[],
  cursor: CursorPlace,
): readonly CommandBlock[] {
  return mayGetNestedPrompt(blocks, cursor.place.line)
    ? blocksAtPrompt(blocks, null, cursor, true)
    : blocks
}

/**
 * Tells whether a prompt on this line can be one of a nested shell: a command of the user
 * runs, or the last prompt of that shell is further up, as after Ctrl+C.
 */
export function mayGetNestedPrompt(blocks: readonly CommandBlock[], line: number): boolean {
  const open = openBlockOf(blocks)
  if (!open || open.starter === 'agent') return false
  return open.starter === 'user' || (open.isNested && open.top.line < line)
}

/**
 * Returns the blocks after the user entered a line at the prompt of a nested shell, whose
 * output starts at `output`. Elsewhere Enter changes nothing.
 *
 * @example blocks = blocksAfterNestedLine(blocks, line, (top) => new PlaceBelow(terminal, top))
 */
export function blocksAfterNestedLine(
  blocks: readonly CommandBlock[],
  line: number,
  outputBelow: (top: LinePlace) => LinePlace,
): readonly CommandBlock[] {
  const open = openBlockOf(blocks)
  if (!open?.isNested || open.starter || open.top.line !== line) return blocks
  return changeOpenBlock(blocks, { starter: 'user', output: outputBelow(open.top) })
}

/** What a program erased: all from `home` on, where the text goes on. */
export interface Erasure {
  home: LinePlace
  /** The first line whose places are gone. It is `home`, or the one below. */
  lostFrom: number
}

function blockAfterErasure(block: CommandBlock, { home, lostFrom }: Erasure): CommandBlock | null {
  const isLost = (place: LinePlace) => place.line >= lostFrom
  const output = block.output && isLost(block.output) ? home : block.output
  if (!block.end) return { ...block, output, top: isLost(block.top) ? home : block.top }
  if (isLost(block.top) || block.top.line >= home.line) return null
  if (block.end.place.line < home.line) return block
  const isOutputLeft = output !== null && output.line < home.line
  return { ...block, output: isOutputLeft ? output : null, end: { place: home, column: 0 } }
}

/**
 * Returns the blocks after a program erased the end of the terminal, as `clear` and
 * Ctrl+L do. A block keeps what is left of it, and the last one goes on.
 *
 * @example blocks = blocksAfterErasure(blocks, { home, lostFrom: home.line })
 */
export function blocksAfterErasure(
  blocks: readonly CommandBlock[],
  erasure: Erasure,
): readonly CommandBlock[] {
  const kept: CommandBlock[] = []
  for (const block of blocks) {
    const left = blockAfterErasure(block, erasure)
    if (left) kept.push(left)
  }
  return kept
}

/**
 * Returns the blocks without those that the terminal forgot, because they are further up
 * than its scrollback goes.
 *
 * @example blocks = blocksInScrollback(blocks)
 */
export function blocksInScrollback(blocks: readonly CommandBlock[]): readonly CommandBlock[] {
  const first = blocks.findIndex(({ end }) => !end || end.place.line > 0)
  if (first === 0) return blocks
  return first < 0 ? [] : blocks.slice(first)
}

/** Tells whether what ran in the block failed. */
export function isFailedBlock({ starter, exitCode }: CommandBlock): boolean {
  return starter !== null && exitCode !== null && exitCode !== 0
}

/** Tells whether the block printed something. One that did not end goes up to `cursor`. */
export function hasOutput({ output, end }: CommandBlock, cursor: CursorPlace): boolean {
  if (!output) return false
  const { place, column } = end ?? cursor
  return place.line > output.line || (place.line === output.line && column > 0)
}

/** The last line that the blocks depend on, or -1 without blocks. */
export function lastPlaceLine(blocks: readonly CommandBlock[]): number {
  const last = blocks.at(-1)
  return last ? (last.end?.place ?? last.output ?? last.top).line : -1
}

/** Returns every place that the blocks depend on. */
export function placesOf(blocks: readonly CommandBlock[]): Set<LinePlace> {
  const places = blocks.flatMap(({ top, output, end }) => [top, output, end?.place])
  return new Set(places.filter((place) => !!place))
}
