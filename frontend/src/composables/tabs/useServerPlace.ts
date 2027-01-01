import { type ComputedRef, computed } from 'vue'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useComingBack } from '../reconnect/useComingBack'

/** Why a panel has no server to show, and the name of the server if there is one. */
export interface ServerPlace {
  place: ComputedRef<'none' | 'waiting' | 'connecting' | 'ended'>
  host: ComputedRef<string>
}

/**
 * Tells a panel about a server what to say while the tab in front has no live session.
 *
 * @example const { place, host } = useServerPlace()
 */
export function useServerPlace(): ServerPlace {
  const tabs = useTabStore()
  const comesBack = useComingBack(() => tabs.activeTab)
  return {
    place: computed(() => {
      if (!tabs.activeTab) return 'none'
      if (tabs.activeTab.waiting) return 'waiting'
      return comesBack.value ? 'connecting' : 'ended'
    }),
    host: computed(() => tabs.activeTab?.label || tabs.activeTab?.address || ''),
  }
}
