import { type ShallowRef, shallowRef } from 'vue'
import type { CellPlace } from '../../types/database/document'

/** The cell that the user types in, with what was in it. */
export interface TypedCell {
  place: CellPlace
  before: string
}

/** What happens to the text of a cell. */
export interface GridTyping {
  current: ShallowRef<TypedCell | null>
  start(place: CellPlace, before: string): void
  /** Hands over the text, unless it is what was there. */
  keep(text: string): void
  cancel(): void
}

/** A field on screen has \n alone, whatever ends the lines of the value. */
const withFieldEnds = (text: string) => text.replace(/\r\n?/g, '\n')

/**
 * Keeps the cell that the user types in. The line ends of a value stay as they were.
 *
 * @example const typing = useGridTyping((place, text) => emit('write', place, text))
 */
export function useGridTyping(write: (place: CellPlace, text: string) => void): GridTyping {
  const current = shallowRef<TypedCell | null>(null)
  return {
    current,
    start: (place, before) => {
      current.value = { place, before }
    },
    keep: (text) => {
      const typed = current.value
      current.value = null
      if (!typed || text === withFieldEnds(typed.before)) return
      const hasPairs = typed.before.includes('\r\n')
      write(typed.place, hasPairs ? text.replaceAll('\n', '\r\n') : text)
    },
    cancel: () => {
      current.value = null
    },
  }
}
