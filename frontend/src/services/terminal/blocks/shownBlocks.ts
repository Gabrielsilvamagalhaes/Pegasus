import type { CommandBlock } from './commandBlocks'

/** The part of the terminal that is on screen, in lines. */
export interface TerminalView {
  firstLine: number
  rows: number
  /** How many lines are in use, up to the one of the cursor. */
  usedLines: number
}

/** A block on screen. `row` counts from the top of the screen. */
export interface ShownBlock {
  block: CommandBlock
  row: number
  rows: number
  /** Whether it starts above the screen. */
  isCut: boolean
}

/** Only the oldest block can start further up than the scrollback goes. */
function topLineOf({ top }: CommandBlock, index: number): number {
  return index === 0 ? Math.max(0, top.line) : top.line
}

function shownPart(block: CommandBlock, topLine: number, view: TerminalView): ShownBlock | null {
  const endLine = block.end ? block.end.place.line : view.usedLines
  const start = Math.max(topLine, view.firstLine)
  const end = Math.min(endLine, view.firstLine + view.rows)
  if (topLine < 0 || end <= start) return null
  return { block, row: start - view.firstLine, rows: end - start, isCut: topLine < view.firstLine }
}

/**
 * Finds the blocks on screen and where each one is.
 *
 * @example for (const { row, rows } of shownBlocks(blocks, view)) draw(row, rows)
 */
export function shownBlocks(blocks: readonly CommandBlock[], view: TerminalView): ShownBlock[] {
  const shown: ShownBlock[] = []
  for (let index = blocks.length - 1; index >= 0; index--) {
    const block = blocks[index] as CommandBlock
    const topLine = topLineOf(block, index)
    const part = shownPart(block, topLine, view)
    if (part) shown.unshift(part)
    if (topLine >= 0 && topLine <= view.firstLine) break
  }
  return shown
}
