import type { Terminal } from '@xterm/xterm'
import './cursorLayer.css'

/** Something drawn over the row of the cursor, a cell for each character. */
export interface CursorLayer {
  /** Shows `cells` from `column` cells behind the cursor on, or hides without any. */
  show(cells: readonly HTMLElement[], column?: number): void
  /** How many cells there are from the cursor to the end of its row. */
  room(): number
  dispose(): void
}

/** Whether the row of the cursor is where the terminal draws it: not when scrolled up. */
function isCursorRowShown({ buffer: { active } }: Terminal): boolean {
  return active.baseY === active.viewportY
}

function createElement(container: HTMLElement, className: string): HTMLElement {
  const layer = document.createElement('div')
  layer.className = `cursor-layer ${className}`
  layer.hidden = true
  layer.setAttribute('aria-hidden', 'true')
  container.append(layer)
  return layer
}

/**
 * A character of a cursor layer.
 *
 * @example layer.show([...text].map((char) => cellOf(char, 'typed-char')))
 */
export function cellOf(text: string, className: string): HTMLElement {
  const cell = document.createElement('span')
  cell.className = `cursor-layer-cell ${className}`
  cell.textContent = text
  return cell
}

/**
 * Creates a layer that a terminal hides behind what it draws at the cursor.
 *
 * @example const layer = createCursorLayer(terminal, container, 'typed-ahead')
 */
export function createCursorLayer(
  terminal: Terminal,
  container: HTMLElement,
  className: string,
): CursorLayer {
  const screen = container.querySelector<HTMLElement>('.xterm-screen') ?? container
  const layer = createElement(container, className)
  const place = (column: number) => {
    const { cursorX, cursorY } = terminal.buffer.active
    const box = screen.getBoundingClientRect()
    const frame = container.getBoundingClientRect()
    const [width, height] = [box.width / terminal.cols, box.height / terminal.rows]
    layer.style.setProperty('--cell-width', `${width}px`)
    layer.style.left = `${box.left - frame.left + (cursorX + column) * width}px`
    layer.style.top = `${box.top - frame.top + cursorY * height}px`
    layer.style.font = `${terminal.options.fontSize}px / ${height}px var(--font-terminal)`
  }
  return {
    show: (cells, column = 0) => {
      layer.hidden = !cells.length || !isCursorRowShown(terminal)
      if (layer.hidden) return
      layer.replaceChildren(...cells)
      place(column)
    },
    room: () => terminal.cols - terminal.buffer.active.cursorX,
    dispose: () => layer.remove(),
  }
}
