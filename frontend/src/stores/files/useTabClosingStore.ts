import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { TabId } from '../../types/tabs/tab'

/** The tab whose closing waits for an answer about texts that are not saved. */
export interface TabClosingStore {
  asked: Ref<TabId | null>
}

/**
 * Lets every button that closes a tab ask through one dialog.
 *
 * @example useTabClosingStore().asked = tab.tabId
 */
export const useTabClosingStore = defineStore(
  'tabClosing',
  (): TabClosingStore => ({ asked: ref<TabId | null>(null) }),
)
