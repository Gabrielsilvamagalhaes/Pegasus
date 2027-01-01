import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { LastTabsStorage } from '../../services/lasttabs/lastTabsStorage'
import type { TabId } from '../../types/tabs/tab'

/** Whether the tabs come back, and whether to say that they did. */
export interface LastTabsStore {
  isOn: Ref<boolean>
  isExplaining: Ref<boolean>
  /** The tabs that came back: their names of before and of now. Null until they are. */
  names: ShallowRef<ReadonlyMap<TabId, TabId> | null>
  load(storage: LastTabsStorage): void
  choose(storage: LastTabsStorage, isOn: boolean): void
  /** Tells the user what happened, the first time alone. */
  explainOnce(storage: LastTabsStorage): void
}

/**
 * The choice about the tabs of the last time, for the settings and for who keeps them.
 *
 * @example useLastTabsStore().choose(storage, false)
 */
export const useLastTabsStore = defineStore('lastTabs', (): LastTabsStore => {
  const isOn = ref(true)
  const isExplaining = ref(false)
  const names = shallowRef<ReadonlyMap<TabId, TabId> | null>(null)
  return {
    isOn,
    isExplaining,
    names,
    load: (storage) => {
      isOn.value = storage.isOn()
    },
    choose: (storage, wanted) => {
      storage.saveChoice(wanted)
      isOn.value = wanted
    },
    explainOnce: (storage) => {
      if (storage.wasExplained()) return
      storage.noteExplained()
      isExplaining.value = true
    },
  }
})
