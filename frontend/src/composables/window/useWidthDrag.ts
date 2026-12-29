import { type EdgeDrag, useEdgeDrag } from './useEdgeDrag'

/** What a handle does with the width of the panel on its right. */
export interface WidthDragTarget {
  /** How wide the panel is on screen now, which a small window can keep under its width. */
  shownWidth(): number
  resize(pixels: number): void
  /** The user is done with one change. */
  done(): void
}

/**
 * Lets the user change the width of a panel by its left edge, with the pointer or with
 * the left and right arrows.
 *
 * @example const drag = useWidthDrag({ shownWidth, resize, done })
 */
export function useWidthDrag({ shownWidth, resize, done }: WidthDragTarget): EdgeDrag {
  return useEdgeDrag('left', { shownSize: shownWidth, resize, done })
}
