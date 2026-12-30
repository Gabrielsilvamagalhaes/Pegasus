/** The sizes of the field that opens a list, of the list itself and of the window. */
export interface OptionsRoom {
  field: Pick<DOMRectReadOnly, 'left' | 'top' | 'bottom'>
  list: { width: number; height: number }
  window: { width: number; height: number }
}

/** Where a list goes in the window, and the most it may take there. */
export interface OptionsPlace {
  left: number
  top: number
  maxHeight: number
}

/** Between the field and its list. */
const gap = 6
/** What stays free at the edges of the window. */
const edge = 8

/**
 * Puts a list under its field, or over it where there is more room. A list that fits
 * neither way is as high as the room.
 *
 * @example placeOptions({ field: button.getBoundingClientRect(), list, window })
 */
export function placeOptions({ field, list, window }: OptionsRoom): OptionsPlace {
  const below = window.height - edge - (field.bottom + gap)
  const above = field.top - gap - edge
  const isBelow = list.height <= below || below >= above
  const maxHeight = Math.max(0, isBelow ? below : above)
  return {
    left: Math.max(edge, Math.min(field.left, window.width - edge - list.width)),
    top: isBelow ? field.bottom + gap : field.top - gap - Math.min(list.height, maxHeight),
    maxHeight,
  }
}
