import type { IMarker, Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'
import { type PromptLine, TypedAhead } from './typedAhead'
import './typedAhead.css'

/** What was typed and not echoed, drawn over the cursor of one terminal. */
export interface DrawnTypedAhead {
  /** Takes in a mark, when the terminal got exactly to it. */
  note(mark: CommandMark): void
  /** Is for when the terminal took in more output. */
  receive(): void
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
    isCursorAtEnd: () => buffer.active.type === 'normal' && !cursorText(buffer.active.cursorX),
    dispose: release,
  }
}

function cellOf(text: string, className: string, width: number): HTMLElement {
  const cell = document.createElement('span')
  cell.className = className
  cell.textContent = text
  cell.style.width = `${width}px`
  return cell
}

/** Puts `text` where the cursor is, with a cursor of its own behind it. */
function draw(layer: HTMLElement, terminal: Terminal, screen: HTMLElement, text: string): void {
  const { cursorX, cursorY, baseY, viewportY } = terminal.buffer.active
  const room = terminal.cols - cursorX - 1
  // Scrolled up, the cursor is elsewhere. Text that does not fit waits for the shell.
  layer.hidden = !text || baseY !== viewportY || text.length > room
  if (layer.hidden) return
  const box = screen.getBoundingClientRect()
  const frame = layer.parentElement?.getBoundingClientRect() ?? box
  const width = box.width / terminal.cols
  const height = box.height / terminal.rows
  layer.replaceChildren(
    ...[...text].map((char) => cellOf(char, 'typed-char', width)),
    cellOf(' ', 'typed-cursor', width),
  )
  layer.style.left = `${box.left - frame.left + cursorX * width}px`
  layer.style.top = `${box.top - frame.top + cursorY * height}px`
  layer.style.font = `${terminal.options.fontSize}px / ${height}px var(--font-terminal)`
}

function createLayer(container: HTMLElement): HTMLElement {
  const layer = document.createElement('div')
  layer.className = 'typed-ahead'
  layer.hidden = true
  layer.setAttribute('aria-hidden', 'true')
  container.append(layer)
  return layer
}

/**
 * Shows what the user types at a prompt before the server echoes it, where that takes long
 * enough to notice. It only draws over the terminal: the text in it is always the server's.
 *
 * @example const typedAhead = drawTypedAhead(terminal, container); typedAhead.receive()
 */
export function drawTypedAhead(terminal: Terminal, container: HTMLElement): DrawnTypedAhead {
  const screen = container.querySelector<HTMLElement>('.xterm-screen') ?? container
  const layer = createLayer(container)
  const line = promptLineOf(terminal)
  const typing = new TypedAhead(line)
  const redraw = () => draw(layer, terminal, screen, typing.unechoed)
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
    dispose: () => {
      for (const part of [...listening, line]) part.dispose()
      layer.remove()
    },
  }
}
