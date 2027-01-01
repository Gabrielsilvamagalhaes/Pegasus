import type {
  AreaBox,
  SplitBoxes,
  SplitLayout,
  SplitNode,
  SplitPath,
  SplitPlace,
  SplitSide,
  SplitWay,
} from '../../types/tabs/split'
import type { TabId } from '../../types/tabs/tab'

const wholeArea: AreaBox = { left: 0, top: 0, width: 1, height: 1 }
/** For rounding: two edges this near are the same one. */
const nearly = 0.001

const placing: Record<SplitSide, { way: SplitWay; isAfter: boolean }> = {
  left: { way: 'row', isAfter: false },
  right: { way: 'row', isAfter: true },
  up: { way: 'column', isAfter: false },
  down: { way: 'column', isAfter: true },
}

/**
 * The tabs of a layout, from the left and from the top.
 *
 * @example tabsIn({ way: 'row', share: 0.5, first: 'tab-1', second: 'tab-2' }) // ['tab-1', 'tab-2']
 */
export function tabsIn(layout: SplitLayout): TabId[] {
  if (typeof layout === 'string') return [layout]
  return [...tabsIn(layout.first), ...tabsIn(layout.second)]
}

/**
 * The layout without a tab, whose companion takes its room. Null when nothing is left.
 *
 * @example withoutTab(layout, 'tab-2') // 'tab-1'
 */
export function withoutTab(layout: SplitLayout, tabId: TabId): SplitLayout | null {
  if (typeof layout === 'string') return layout === tabId ? null : layout
  const first = withoutTab(layout.first, tabId)
  const second = withoutTab(layout.second, tabId)
  if (!first || !second) return first ?? second
  return first === layout.first && second === layout.second ? layout : { ...layout, first, second }
}

/**
 * The layout with a tab at a side of another, each with half of the room.
 *
 * @example placedBeside('tab-1', 'tab-2', { tabId: 'tab-1', side: 'right' })
 */
export function placedBeside(layout: SplitLayout, added: TabId, place: SplitPlace): SplitLayout {
  if (typeof layout !== 'string') {
    const first = placedBeside(layout.first, added, place)
    return { ...layout, first, second: placedBeside(layout.second, added, place) }
  }
  if (layout !== place.tabId) return layout
  const { way, isAfter } = placing[place.side]
  const [first, second] = isAfter ? [layout, added] : [added, layout]
  return { way, share: 0.5, first, second }
}

/** The parts of a layout that stand beside each other, each as a column. */
function columnsIn(layout: SplitLayout): SplitLayout[] {
  if (typeof layout === 'string' || layout.way === 'column') return [layout]
  return [...columnsIn(layout.first), ...columnsIn(layout.second)]
}

function withEvenColumns(layout: SplitLayout): SplitLayout {
  if (typeof layout === 'string' || layout.way === 'column') return layout
  const share = columnsIn(layout.first).length / columnsIn(layout).length
  const first = withEvenColumns(layout.first)
  return { ...layout, share, first, second: withEvenColumns(layout.second) }
}

/** Makes the columns that the tab is one of equally wide, and leaves the rest as it is. */
function evenAround(layout: SplitLayout, tabId: TabId): SplitLayout {
  if (typeof layout === 'string') return layout
  if (layout.way === 'row' && columnsIn(layout).includes(tabId)) return withEvenColumns(layout)
  const first = evenAround(layout.first, tabId)
  return { ...layout, first, second: evenAround(layout.second, tabId) }
}

/**
 * The layout with one more column at the right of a tab. All columns there get the same
 * width: with halves of halves the fourth one would have no room for a command.
 *
 * @example withColumn('tab-1', 'tab-2', 'tab-1') // tab-1 and tab-2, half each
 */
export function withColumn(layout: SplitLayout, added: TabId, besides: TabId): SplitLayout {
  return evenAround(placedBeside(layout, added, { tabId: besides, side: 'right' }), added)
}

/**
 * The layout with another size for the two parts of one of its splits.
 *
 * @example withShare(layout, ['first'], 0.3)
 */
export function withShare(layout: SplitNode, path: SplitPath, share: number): SplitNode {
  const [part, ...rest] = path
  if (!part) return { ...layout, share }
  const inner = layout[part]
  if (typeof inner === 'string') return layout
  return { ...layout, [part]: withShare(inner, rest, share) }
}

/** The two parts of a box. */
function halvesOf(box: AreaBox, way: SplitWay, share: number): [AreaBox, AreaBox] {
  if (way === 'row') {
    const width = box.width * share
    return [
      { ...box, width },
      { ...box, left: box.left + width, width: box.width - width },
    ]
  }
  const height = box.height * share
  return [
    { ...box, height },
    { ...box, top: box.top + height, height: box.height - height },
  ]
}

/**
 * Where a layout puts its tabs, in parts of the whole area.
 *
 * @example boxesOf(layout).panes.get('tab-1')?.width // 0.5
 */
export function boxesOf(layout: SplitLayout): SplitBoxes {
  const boxes: SplitBoxes = { panes: new Map(), lines: [] }
  const lay = (part: SplitLayout, box: AreaBox, path: SplitPath): void => {
    if (typeof part === 'string') {
      boxes.panes.set(part, box)
      return
    }
    const { way, share } = part
    boxes.lines.push({ path, way, share, box })
    const [first, second] = halvesOf(box, way, share)
    lay(part.first, first, [...path, 'first'])
    lay(part.second, second, [...path, 'second'])
  }
  lay(layout, wholeArea, [])
  return boxes
}

const isToThe: Record<SplitSide, (from: AreaBox, to: AreaBox) => boolean> = {
  left: (from, to) => to.left + to.width <= from.left + nearly,
  right: (from, to) => to.left >= from.left + from.width - nearly,
  up: (from, to) => to.top + to.height <= from.top + nearly,
  down: (from, to) => to.top >= from.top + from.height - nearly,
}

function distance(one: AreaBox, other: AreaBox): number {
  const across = one.left + one.width / 2 - other.left - other.width / 2
  const along = one.top + one.height / 2 - other.top - other.height / 2
  return Math.hypot(across, along)
}

/**
 * The nearest tab at a side of another, null when there is none.
 *
 * @example tabToThe('right', layout, 'tab-1') // 'tab-2'
 */
export function tabToThe(side: SplitSide, layout: SplitLayout, tabId: TabId): TabId | null {
  const { panes } = boxesOf(layout)
  const from = panes.get(tabId)
  if (!from) return null
  const [nearest] = [...panes]
    .filter(([, box]) => isToThe[side](from, box))
    .sort(([, one], [, other]) => distance(from, one) - distance(from, other))
  return nearest?.[0] ?? null
}

/** The side of a box that a point in it is nearest to. */
function nearestSide(box: AreaBox, x: number, y: number): SplitSide {
  const across = (x - box.left) / box.width
  const along = (y - box.top) / box.height
  const gaps: Record<SplitSide, number> = {
    left: across,
    right: 1 - across,
    up: along,
    down: 1 - along,
  }
  const sides = Object.keys(gaps) as SplitSide[]
  return sides.reduce((best, side) => (gaps[side] < gaps[best] ? side : best))
}

/**
 * The tab under a point, and the side of it that is nearest to the point.
 *
 * @example placeAt(boxesOf(layout).panes, 0.9, 0.5) // { tabId: 'tab-2', side: 'right' }
 */
export function placeAt(
  panes: ReadonlyMap<TabId, AreaBox>,
  x: number,
  y: number,
): SplitPlace | null {
  for (const [tabId, box] of panes) {
    const isAcross = x >= box.left && x < box.left + box.width
    const isAlong = y >= box.top && y < box.top + box.height
    if (isAcross && isAlong) return { tabId, side: nearestSide(box, x, y) }
  }
  return null
}

/**
 * The half of a box that a terminal dropped at that side would take.
 *
 * @example halfAt({ left: 0, top: 0, width: 1, height: 1 }, 'down') // the lower half
 */
export function halfAt(box: AreaBox, side: SplitSide): AreaBox {
  const { way, isAfter } = placing[side]
  return halvesOf(box, way, 0.5)[isAfter ? 1 : 0]
}

/**
 * The splits without a tab. One that is left with a single tab is no split any more.
 *
 * @example layouts.value = splitsWithout(layouts.value, 'tab-2')
 */
export function splitsWithout(splits: readonly SplitNode[], tabId: TabId): SplitNode[] {
  return splits
    .map((split) => withoutTab(split, tabId))
    .filter((left): left is SplitNode => left !== null && typeof left !== 'string')
}

/**
 * The tab that takes the room of another one when that one leaves.
 *
 * @example companionOf({ way: 'row', share: 0.5, first: 'tab-1', second: 'tab-2' }, 'tab-2') // 'tab-1'
 */
export function companionOf(layout: SplitLayout, tabId: TabId): TabId | null {
  if (typeof layout === 'string') return null
  const { first, second } = layout
  if (first === tabId) return tabsIn(second)[0] ?? null
  if (second === tabId) return tabsIn(first).at(-1) ?? null
  return companionOf(first, tabId) ?? companionOf(second, tabId)
}
