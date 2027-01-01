import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { AutoReconnectStorage } from '../../services/reconnect/autoReconnectStorage'

/** Whether lost connections come back by themselves, as the user chose. */
export interface AutoReconnectStore {
  isOn: Ref<boolean>
  load(storage: AutoReconnectStorage): void
  /** Counts at once, also for the tabs that are trying. */
  change(storage: AutoReconnectStorage, isOn: boolean): void
}

/**
 * One choice for every tab.
 *
 * @example useAutoReconnectStore().change(storage, false)
 */
export const useAutoReconnectStore = defineStore('autoReconnect', (): AutoReconnectStore => {
  const isOn = ref(false)
  return {
    isOn,
    load: (storage) => {
      isOn.value = storage.load()
    },
    change: (storage, wanted) => {
      isOn.value = wanted
      storage.save(wanted)
    },
  }
})
