import type { ListKey } from '../../types/tabs/tabList'

/** Where a row of the list is on screen, from top to bottom. */
export interface RowSpan {
  top: number
  bottom: number
}

/**
 * The order after some tabs moved to before the entry at `index`. The index after the last
 * entry is the end of the list. The tabs of an entry stay together.
 *
 * @example movedInOrder([['a', 'b'], ['c']], ['a', 'b'], 2) // ['c', 'a', 'b']
 */
export function movedInOrder(
  entries: readonly (readonly ListKey[])[],
  moving: readonly ListKey[],
  index: number,
): ListKey[] {
  const others = (part: readonly (readonly ListKey[])[]) =>
    part.flat().filter((key) => !moving.includes(key))
  return [...others(entries.slice(0, index)), ...moving, ...others(entries.slice(index))]
}

/**
 * The index of the entry that something let go of at `y` lands before: the first one whose
 * middle is below it.
 *
 * @example landingAt([{ top: 0, bottom: 50 }, { top: 50, bottom: 100 }], 60) // 1
 */
export function landingAt(rows: readonly RowSpan[], y: number): number {
  const below = rows.findIndex(({ top, bottom }) => y < (top + bottom) / 2)
  return below < 0 ? rows.length : below
}

/**
 * How far to scroll in one frame while a drag is at an edge of the list: more the closer it
 * gets. Negative is up, and 0 is away from the edges.
 *
 * @example edgeScroll({ top: 0, bottom: 300 }, 295) // 7
 */
export function edgeScroll({ top, bottom }: RowSpan, y: number): number {
  const reach = 28
  const speed = (distance: number) => Math.ceil((reach - Math.max(0, distance)) / 4)
  if (y - top < reach) return -speed(y - top)
  return bottom - y < reach ? speed(bottom - y) : 0
}
