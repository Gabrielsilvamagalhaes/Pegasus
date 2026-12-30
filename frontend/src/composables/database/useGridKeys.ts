import type { CellPlace } from '../../types/database/document'

/** The part of a grid that its keys work on. */
export interface GridKeyParts {
  /** The keys of the rows, in order. */
  rows(): readonly string[]
  columnCount(): number
  /** The picked cell, or the first one. */
  picked(): CellPlace
  pick(place: CellPlace): void
  /** Starts typing in the cell, if it can be changed. */
  type(place: CellPlace): void
  copy(place: CellPlace): void
}

/** How far each key goes, in rows and columns. */
const steps: Record<string, readonly [number, number]> = {
  ArrowUp: [-1, 0],
  ArrowDown: [1, 0],
  ArrowLeft: [0, -1],
  ArrowRight: [0, 1],
  PageUp: [-20, 0],
  PageDown: [20, 0],
}

const within = (value: number, count: number) => Math.max(0, Math.min(value, count - 1))

function placeAfter(parts: GridKeyParts, { row, column }: CellPlace, key: string) {
  const step = steps[key]
  const rows = parts.rows()
  if (!step) return null
  const next = rows[within(rows.indexOf(row) + step[0], rows.length)]
  if (next === undefined) return null
  return { row: next, column: within(column + step[1], parts.columnCount()) }
}

/** Ctrl+C copies the text that the user marked, if any. */
const copiesCell = (event: KeyboardEvent) =>
  (event.ctrlKey || event.metaKey) &&
  event.key.toLowerCase() === 'c' &&
  !window.getSelection()?.toString()

/**
 * Returns the listener for the keys of a grid: arrows move, Enter types, Ctrl+C copies.
 *
 * @example <table @keydown="onGridKey">
 */
export function useGridKeys(parts: GridKeyParts): (event: KeyboardEvent) => void {
  return (event) => {
    const picked = parts.picked()
    const next = placeAfter(parts, picked, event.key)
    if (next) parts.pick(next)
    else if (event.key === 'Enter' || event.key === 'F2') parts.type(picked)
    else if (copiesCell(event)) parts.copy(picked)
    else return
    event.preventDefault()
  }
}
