import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { LastTabsStorage } from '../../services/lasttabs/lastTabsStorage'

/** Whether the tabs come back, and whether to say that they did. */
export interface LastTabsStore {
  isOn: Ref<boolean>
  isExplaining: Ref<boolean>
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
  return {
    isOn,
    isExplaining,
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
