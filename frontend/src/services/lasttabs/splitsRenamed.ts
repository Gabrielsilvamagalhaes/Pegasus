import type { SplitLayout, SplitNode } from '../../types/tabs/split'
import type { TabId } from '../../types/tabs/tab'

function renamed(layout: SplitLayout, names: ReadonlyMap<TabId, TabId>): SplitLayout {
  if (typeof layout === 'string') return names.get(layout) ?? layout
  return { ...layout, first: renamed(layout.first, names), second: renamed(layout.second, names) }
}

/**
 * The splits of the last time with the names that their tabs have now.
 *
 * @example splitsRenamed(saved.splits, new Map([['tab-4', 'tab-1'], ['tab-7', 'tab-2']]))
 */
export function splitsRenamed(
  splits: readonly SplitNode[],
  names: ReadonlyMap<TabId, TabId>,
): SplitNode[] {
  return splits.map((split) => ({
    ...split,
    first: renamed(split.first, names),
    second: renamed(split.second, names),
  }))
}
