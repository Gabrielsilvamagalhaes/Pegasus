import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { FolderTree } from '../../types/files/folderTree'
import type { SessionTab, TabId } from '../../types/tabs/tab'

/** What each tab shows of the files of its server. */
export interface FolderTreeStore {
  trees: Ref<Record<TabId, FolderTree>>
  /** The tree of the tab, which is empty at first. */
  treeOf(tab: SessionTab): FolderTree
  keepTabs(tabIds: readonly TabId[]): void
}

function emptyTree({ sessionId }: SessionTab): FolderTree {
  return { sessionId, root: '', folders: new Map(), unfolded: new Set(), current: '' }
}

/**
 * The trees of files, which stay while the user looks at another tab or view.
 *
 * @example const tree = useFolderTreeStore().treeOf(tab)
 */
export const useFolderTreeStore = defineStore('folderTree', (): FolderTreeStore => {
  const trees = ref<Record<TabId, FolderTree>>({})
  return {
    trees,
    treeOf: (tab) => {
      trees.value[tab.tabId] ??= emptyTree(tab)
      return trees.value[tab.tabId] as FolderTree
    },
    keepTabs: (tabIds) => {
      for (const tabId of Object.keys(trees.value)) {
        if (!tabIds.includes(tabId)) delete trees.value[tabId]
      }
    },
  }
})
