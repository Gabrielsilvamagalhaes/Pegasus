import { type ComputedRef, computed, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ShareService } from '../../services/share/shareService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabAccessStore } from '../../stores/share/useTabAccessStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TabAccess } from '../../types/share/share'
import type { SessionTab } from '../../types/tabs/tab'

/** Whether agents can use one tab, and the choice of the user about it. */
export interface TabAccessChoice {
  /** `out_of_reach` as well for a tab that ended, or that is the agent's. */
  access: ComputedRef<TabAccess>
  /** Why the last choice did not count. */
  failure: ShallowRef<CallFailure | null>
  setPrivate(isPrivate: boolean): Promise<void>
}

async function readAccess(service: ShareService, tab: SessionTab): Promise<void> {
  try {
    await useTabAccessStore().read(service, tab.sessionId)
  } catch (error) {
    console.info(JSON.stringify({ event: 'tab_access_unread', reason: String(error) }))
  }
}

/**
 * Follows whether agents can use a tab of the user. It is read again when the tab comes on
 * screen and when a host may have changed, as the switch of the host decides it too.
 *
 * @example const { access, setPrivate } = useTabAccess(service, () => props.tab)
 */
export function useTabAccess(service: ShareService, tab: () => SessionTab): TabAccessChoice {
  const store = useTabAccessStore()
  const tabs = useTabStore()
  const split = useSplitStore()
  const hosts = useHostStore()
  // Also beside the one in front: the note over a private tab shows there too.
  const isVisible = computed(() => split.isVisible(tab().tabId))
  const failure = shallowRef<CallFailure | null>(null)
  const isUsers = computed(() => tab().opener === 'user' && !tab().endReason)
  watch(
    () => [
      tab().sessionId,
      isUsers.value,
      isVisible.value,
      tabs.activeTabId,
      hosts.hosts,
      hosts.editing,
    ],
    () => {
      failure.value = null
      if (isUsers.value && isVisible.value) void readAccess(service, tab())
    },
    { immediate: true },
  )
  async function setPrivate(isPrivate: boolean): Promise<void> {
    failure.value = null
    try {
      await store.setPrivate(service, tab().sessionId, isPrivate)
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  const access = computed(() =>
    isUsers.value ? store.accessOf(tab().sessionId) : ('out_of_reach' as const),
  )
  return { access, failure, setPrivate }
}
