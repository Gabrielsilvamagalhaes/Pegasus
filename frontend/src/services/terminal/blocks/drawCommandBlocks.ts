import type { IDisposable, Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'
import { type BlockTexts, createBlockLayers, type DrawnBlock } from './blockLayers'
import { outputText } from './blockOutput'
import { cursorLine, cursorNow } from './bufferPlaces'
import { type CommandBlock, hasOutput, isCommandRunning } from './commandBlocks'
import { followPointer } from './followPointer'
import { NestedPrompts } from './nestedPrompts'
import { type ShownBlock, shownBlocks } from './shownBlocks'
import { TrackedBlocks } from './trackedBlocks'

/** What the blocks need from outside of the terminal. */
export interface BlockSurroundings {
  texts: BlockTexts
  /** Resolves to whether the output got to the clipboard. */
  onCopyOutput(output: string): Promise<boolean>
}

/** The blocks drawn around the text of one terminal. */
export interface DrawnCommandBlocks {
  /** Takes in a mark, when the terminal got exactly to it. */
  note(mark: CommandMark): void
  isRunning(): boolean
  /** Ends the blocks of a lost session, with the cursor on the free line below it. */
  noteLoss(): void
  dispose(): void
}

/** Runs `draw` once before the next frame, however often it is asked to. */
function drawPerFrame(draw: () => void) {
  let frame = 0
  return {
    request: () => {
      frame ||= requestAnimationFrame(() => {
        frame = 0
        draw()
      })
    },
    cancel: () => cancelAnimationFrame(frame),
  }
}

/** How many of the first rows of a block its labels may go to. */
const labelRows = 3

/**
 * The first row whose text ends before labels at the right edge, or the first of all.
 * Labels of a block that starts above the screen stay at its top while it scrolls.
 */
function labelRowOf(terminal: Terminal, shown: ShownBlock, labelColumns: number): number {
  if (shown.isCut) return 0
  const { active } = terminal.buffer
  const start = Math.max(0, terminal.cols - Math.ceil(labelColumns) - 1)
  for (let row = 0; row < Math.min(shown.rows, labelRows); row++) {
    const line = active.getLine(active.viewportY + shown.row + row)
    if (!line?.translateToString(true, start)) return row
  }
  return 0
}

function shownOn(terminal: Terminal, blocks: readonly CommandBlock[]): ShownBlock[] {
  const { active } = terminal.buffer
  if (active.type === 'alternate') return []
  const usedLines = cursorLine(terminal) + 1
  return shownBlocks(blocks, { firstLine: active.viewportY, rows: terminal.rows, usedLines })
}

/** The row where the output starts, counted from the first one of the block on screen. */
function outputRowOf(terminal: Terminal, { block, row }: ShownBlock): number {
  if (!block.output) return 0
  return Math.max(0, block.output.line - terminal.buffer.active.viewportY - row)
}

/** The blocks on screen, with all that depends on the size of a cell. */
function toDrawnBlocks(
  terminal: Terminal,
  blocks: readonly CommandBlock[],
  cell: { width: number; height: number },
  pointedRow: number,
): DrawnBlock[] {
  const cursor = cursorNow(terminal)
  return shownOn(terminal, blocks).map((shown) => ({
    ...shown,
    canCopy: hasOutput(shown.block, cursor),
    labelRow: (labelsWidth) => labelRowOf(terminal, shown, labelsWidth / cell.width),
    outputRow: outputRowOf(terminal, shown),
    isPointedAt: pointedRow >= shown.row && pointedRow < shown.row + shown.rows,
  }))
}

/** What the block printed, up to now if its command still runs. */
function printedBy(terminal: Terminal, block: CommandBlock): string {
  const end = block.end ?? cursorNow(terminal)
  return outputText(terminal.buffer.normal, { ...block, end })
}

/** Calls `listener` whenever the blocks may be elsewhere on screen. */
function onScreenChange(terminal: Terminal, listener: () => void): () => void {
  const listening: IDisposable[] = [
    terminal.onRender(listener),
    terminal.onScroll(listener),
    terminal.onResize(listener),
    terminal.buffer.onBufferChange(listener),
  ]
  return () => {
    for (const each of listening) each.dispose()
  }
}

function screenOf(container: HTMLElement): HTMLElement {
  const screen = container.querySelector<HTMLElement>('.xterm-screen')
  if (!screen) throw new Error('invalid terminal: not open; expected one with a screen')
  return screen
}

/**
 * Draws the blocks of the commands of a session around the text of its terminal. Without
 * marks it draws nothing.
 *
 * @example const blocks = drawCommandBlocks(terminal, container, { texts, onCopyOutput })
 */
export function drawCommandBlocks(
  terminal: Terminal,
  container: HTMLElement,
  { texts, onCopyOutput }: BlockSurroundings,
): DrawnCommandBlocks {
  const screen = screenOf(container)
  const layers = createBlockLayers(container, {
    texts,
    onCopyClick: (block) => onCopyOutput(printedBy(terminal, block)),
  })
  const frame = drawPerFrame(() => {
    blocks.tidy()
    const box = screen.getBoundingClientRect()
    const cell = { width: box.width / terminal.cols, height: box.height / terminal.rows }
    const pointedRow = pointer.rowAt(cell.height)
    layers.draw(toDrawnBlocks(terminal, blocks.current, cell, pointedRow), cell.height)
  })
  const requestIfAny = () => {
    if (blocks.current.length > 0) frame.request()
  }
  const blocks = new TrackedBlocks(terminal, frame.request)
  const nestedPrompts = new NestedPrompts(terminal, blocks)
  const pointer = followPointer(container, screen, requestIfAny)
  const stopListening = onScreenChange(terminal, requestIfAny)
  const parts = [{ dispose: stopListening }, { dispose: pointer.stop }, { dispose: frame.cancel }]
  return {
    note: (mark) => blocks.note(mark),
    isRunning: () => isCommandRunning(blocks.current),
    noteLoss: () => blocks.noteLoss(),
    dispose: () => {
      for (const part of [...parts, nestedPrompts, blocks, layers]) part.dispose()
    },
  }
}
