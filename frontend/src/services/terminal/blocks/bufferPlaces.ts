import type { IDisposable, IMarker, Terminal } from '@xterm/xterm'
import type { CursorPlace, LinePlace } from './commandBlocks'

/** The line of the cursor, counted from the oldest one the terminal keeps. */
export function cursorLine({ buffer: { active } }: Terminal): number {
  return active.baseY + active.cursorY
}

function isAlternateScreen(terminal: Terminal): boolean {
  return terminal.buffer.active.type === 'alternate'
}

/**
 * A line that xterm.js keeps track of. One that is about to be erased cannot be marked,
 * so it counts from the line above until `settle`.
 */
export class BufferPlace implements LinePlace {
  private constructor(
    private marker: IMarker | null,
    private linesBelow: number,
  ) {}

  /** Marks the line `offset` lines from the cursor. The alternate screen has none. */
  static at(terminal: Terminal, offset: number): BufferPlace | null {
    // xterm.js would mark a line of the alternate screen, which no block is on.
    if (isAlternateScreen(terminal)) return null
    return new BufferPlace(terminal.registerMarker(offset), 0)
  }

  /** Is for a line that is about to be erased. */
  static ofErased(terminal: Terminal, line: number): BufferPlace {
    const above = line > 0 ? BufferPlace.at(terminal, line - 1 - cursorLine(terminal)) : null
    return new BufferPlace(above?.marker ?? null, above ? 1 : 0)
  }

  /** The first line has none above it, and stays the first. */
  get line(): number {
    return this.marker ? this.marker.line + this.linesBelow : 0
  }

  /** Marks the line itself, once it was erased. */
  settle(terminal: Terminal): void {
    if (this.marker && this.linesBelow === 0) return
    const own = BufferPlace.at(terminal, this.line - cursorLine(terminal))
    if (!own) return
    this.marker?.dispose()
    this.marker = own.marker
    this.linesBelow = 0
  }

  dispose(): void {
    this.marker?.dispose()
  }
}

/**
 * The line below the text that starts at `top`, however many rows that takes. Is for a
 * command whose end the terminal may not have yet.
 */
export class PlaceBelow implements LinePlace {
  constructor(
    private readonly terminal: Terminal,
    private readonly top: LinePlace,
  ) {}

  get line(): number {
    let below = this.top.line + 1
    while (this.terminal.buffer.normal.getLine(below)?.isWrapped) below++
    return below
  }
}

/** The place of a cursor in the buffer of xterm.js. */
export interface BufferCursor extends CursorPlace {
  readonly place: BufferPlace
}

/**
 * Returns where the cursor is now, without a mark. Behind text its place is the start of
 * that, since a wider terminal joins the rows that follow.
 *
 * @example const { place, column } = cursorNow(terminal)
 */
export function cursorNow(terminal: Terminal): CursorPlace {
  const { active } = terminal.buffer
  const line = cursorLine(terminal)
  let rowsAbove = 0
  if (active.cursorX > 0) while (active.getLine(line - rowsAbove)?.isWrapped) rowsAbove++
  return {
    place: { line: line - rowsAbove },
    column: rowsAbove * terminal.cols + active.cursorX,
  }
}

/**
 * Marks where the cursor is, or returns null on the alternate screen.
 *
 * @example const cursor = placeOfCursor(terminal)
 */
export function placeOfCursor(terminal: Terminal): BufferCursor | null {
  const { place: start, column } = cursorNow(terminal)
  const place = BufferPlace.at(terminal, start.line - cursorLine(terminal))
  return place && { place, column }
}

/**
 * Calls `listener` right before a program erases the terminal from `line` on, or resets
 * it. The marks from `lostFrom` on go with that, which is `line` or the one below.
 *
 * @example const watch = watchErasures(terminal, (line, lostFrom) => forget(lostFrom))
 */
export function watchErasures(
  terminal: Terminal,
  listener: (line: number, lostFrom: number) => void,
): IDisposable {
  const erase = (line: number, lostFrom: number) => {
    listener(line, lostFrom)
    return false // xterm.js does the rest
  }
  const onErase = terminal.parser.registerCsiHandler({ final: 'J' }, ([part]) => {
    if (isAlternateScreen(terminal) || part === 3) return false
    // From the cursor on, the marks of its own line stay. Else it is the whole screen.
    const line = part ? terminal.buffer.active.baseY : cursorLine(terminal)
    return erase(line, part ? line : line + 1)
  })
  const onReset = terminal.parser.registerEscHandler({ final: 'c' }, () => erase(0, 0))
  return {
    dispose: () => {
      onErase.dispose()
      onReset.dispose()
    },
  }
}
