import type { IDisposable, Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'
import { BufferPlace, cursorNow, PlaceBelow, placeOfCursor, watchErasures } from './bufferPlaces'
import {
  blocksAfterErasure,
  blocksAfterLoss,
  blocksAfterMark,
  blocksAfterNestedLine,
  blocksAtNestedPrompt,
  blocksInScrollback,
  type CommandBlock,
  type LinePlace,
  lastPlaceLine,
  mayGetNestedPrompt,
  placesOf,
} from './commandBlocks'

/**
 * The blocks of a terminal, whose places move with its text. It gives up the places that
 * no block needs anymore.
 *
 * @example const blocks = new TrackedBlocks(terminal, () => redraw(blocks.current))
 */
export class TrackedBlocks {
  private blocks: readonly CommandBlock[] = []
  private readonly places = new Set<BufferPlace>()
  private readonly erasures: IDisposable

  constructor(
    private readonly terminal: Terminal,
    private readonly onChange: () => void,
  ) {
    this.erasures = watchErasures(terminal, (line, lostFrom) => this.erase(line, lostFrom))
  }

  /** The oldest one first. */
  get current(): readonly CommandBlock[] {
    return this.blocks
  }

  /** Takes in a mark, when the terminal got exactly to it. */
  note(mark: CommandMark): void {
    this.settle()
    const cursor = placeOfCursor(this.terminal)
    if (cursor) this.places.add(cursor.place)
    this.change(blocksInScrollback(blocksAfterMark(this.blocks, mark, cursor)))
  }

  /** Takes in that the session was lost, with the cursor on the free line below it. */
  noteLoss(): void {
    this.settle()
    const cursor = placeOfCursor(this.terminal)
    if (!cursor) return
    this.places.add(cursor.place)
    this.change(blocksAfterLoss(this.blocks, cursor))
  }

  /** Tells whether a prompt where the cursor is can be one of a nested shell. */
  get awaitsNestedPrompt(): boolean {
    return mayGetNestedPrompt(this.blocks, cursorNow(this.terminal).place.line)
  }

  /** Takes in a prompt of a nested shell, `column` cells into the line of the cursor. */
  noteNestedPrompt(column: number): void {
    if (!this.awaitsNestedPrompt) return
    this.settle()
    const cursor = placeOfCursor(this.terminal)
    if (!cursor) return
    this.places.add(cursor.place)
    this.change(blocksAtNestedPrompt(this.blocks, { place: cursor.place, column }))
  }

  /** Takes in that the user pressed Enter, which only counts at such a prompt. */
  noteNestedLine(): void {
    const { line } = cursorNow(this.terminal).place
    const outputBelow = (top: LinePlace) => new PlaceBelow(this.terminal, top)
    const next = blocksAfterNestedLine(this.blocks, line, outputBelow)
    if (next !== this.blocks) this.change(next)
  }

  /** Is for between two pieces of output, when no mark came for long. */
  tidy(): void {
    this.settle()
    const left = blocksInScrollback(this.blocks)
    if (left !== this.blocks) this.change(left)
  }

  dispose(): void {
    this.erasures.dispose()
  }

  private erase(line: number, lostFrom: number): void {
    if (lastPlaceLine(this.blocks) < lostFrom) return
    const home = BufferPlace.ofErased(this.terminal, line)
    this.places.add(home)
    this.change(blocksAfterErasure(this.blocks, { home, lostFrom }))
  }

  private settle(): void {
    for (const place of this.places) place.settle(this.terminal)
  }

  private change(next: readonly CommandBlock[]): void {
    this.blocks = next
    const needed = placesOf(next)
    for (const place of this.places) {
      if (needed.has(place)) continue
      place.dispose()
      this.places.delete(place)
    }
    this.onChange()
  }
}
