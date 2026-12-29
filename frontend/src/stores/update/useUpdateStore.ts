import { defineStore } from 'pinia'
import { effectScope } from 'vue'
import { type Update, useUpdate } from '../../composables/update/useUpdate'
import type { UpdateService } from '../../services/update/updateService'

/** One update for every place that shows it. */
export interface UpdateStore {
  /** Reads the state for the first caller. Later ones share what it follows. */
  updateOf(service: UpdateService): Update
}

/**
 * The update of Pegasus, for the sidebar, the toast and the settings: what is pressed in one
 * shows in the others. It lives as long as the window.
 *
 * @example const { state, install } = useUpdateStore().updateOf(service)
 */
export const useUpdateStore = defineStore('update', (): UpdateStore => {
  // Detached: the component that asks first may leave before the others.
  const scope = effectScope(true)
  let shared: Update | undefined
  return {
    updateOf: (service) => {
      shared ??= scope.run(() => useUpdate(service))
      if (!shared) throw new Error('update: stopped; expected a live window')
      return shared
    },
  }
})
