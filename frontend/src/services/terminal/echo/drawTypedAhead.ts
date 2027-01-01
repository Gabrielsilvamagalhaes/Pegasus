import type { IMarker, Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'
import { cellOf, createCursorLayer } from './cursorLayer'
import { type PromptLine, TypedAhead } from './typedAhead'
import './typedAhead.css'

/** What was typed and not echoed, drawn over the cursor of one terminal. */
export interface DrawnTypedAhead {
  /** Takes in a mark, when the terminal got exactly to it. */
  note(mark: CommandMark): void
  /** Is for when the terminal took in more output. */
  receive(): void
  /** What was typed and not echoed, however fast the echo is, or null when nobody knows. */
  pending(): string | null
  /** The session was lost: what had no echo never will. */
  noteLoss(): void
  dispose(): void
}

function promptLineOf(terminal: Terminal): PromptLine & { dispose(): void } {
  let marker: IMarker | undefined
  let column = 0
  const { buffer } = terminal
  const cursorText = (start: number, end?: number) =>
    buffer.active
      .getLine(buffer.active.baseY + buffer.active.cursorY)
      ?.translateToString(end === undefined, start, end) ?? ''
  const release = () => marker?.dispose()
  return {
    markCursor: () => {
      release()
      marker = terminal.registerMarker(0)
      column = buffer.active.cursorX
    },
    textSinceMark: () => {
      const { baseY, cursorX, cursorY, type } = buffer.active
      if (type === 'alternate' || marker?.line !== baseY + cursorY || cursorX < column) return null
      return cursorText(column, cursorX)
    },
    isCursorAtEnd: () =>
      buffer.active.type === 'normal' && !cursorText(buffer.active.cursorX).trim(),
    dispose: release,
  }
}

/** The text with a cursor of its own behind it. What does not fit waits for the shell. */
function typedCells(text: string, room: number): HTMLElement[] {
  if (!text || text.length >= room) return []
  return [...[...text].map((char) => cellOf(char, 'typed-char')), cellOf(' ', 'typed-cursor')]
}

/**
 * Shows what the user types at a prompt before the server echoes it, where that takes long
 * enough to notice. It only draws over the terminal: the text in it is always the server's.
 *
 * @example const typedAhead = drawTypedAhead(terminal, container); typedAhead.receive()
 */
export function drawTypedAhead(terminal: Terminal, container: HTMLElement): DrawnTypedAhead {
  const layer = createCursorLayer(terminal, container, 'typed-ahead')
  const line = promptLineOf(terminal)
  const typing = new TypedAhead(line)
  const redraw = () => layer.show(typedCells(typing.unechoed, layer.room()))
  const listening = [
    terminal.onData((text) => {
      typing.type(text, performance.now())
      redraw()
    }),
    terminal.onScroll(redraw),
    terminal.onResize(redraw),
  ]
  return {
    note: (mark) => {
      typing.note(mark)
      redraw()
    },
    receive: () => {
      typing.receive(performance.now())
      redraw()
    },
    noteLoss: () => {
      typing.noteLoss()
      redraw()
    },
    pending: () => typing.pendingAt(performance.now()),
    dispose: () => {
      for (const part of [...listening, line, layer]) part.dispose()
    },
  }
}
