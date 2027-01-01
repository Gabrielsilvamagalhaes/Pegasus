import type { TabId } from './tab'
import type { ViewId, ViewTab } from './viewTab'

/** A tab of any kind, as the list knows it. */
export type ListKey = TabId | ViewId

/** One thing in the list of tabs: it moves whole. `key` is the first tab in it. */
export type ListEntry =
  | { kind: 'terminals'; key: ListKey; tabIds: TabId[] }
  | { kind: 'view'; key: ListKey; view: ViewTab }
