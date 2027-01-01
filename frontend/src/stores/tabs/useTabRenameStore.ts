import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { TabId } from '../../types/tabs/tab'

/** The tab whose name is being typed, in its row of the list. */
export interface TabRenameStore {
  renamed: Ref<TabId | null>
}

/**
 * Which tab asks for a name. Only one does at a time: see useTabRenaming.ts.
 *
 * @example if (useTabRenameStore().renamed === tab.tabId) showField()
 */
export const useTabRenameStore = defineStore(
  'tabRename',
  (): TabRenameStore => ({ renamed: ref<TabId | null>(null) }),
)
