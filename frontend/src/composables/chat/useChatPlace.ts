import { type ComputedRef, computed, type Ref } from 'vue'
import type { ShareService } from '../../services/share/shareService'
import type { ChatPlaceChoice } from '../../stores/chat/useChatStore'
import { useTabAccessStore } from '../../stores/share/useTabAccessStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import type { ChatMessage } from '../../types/chat/chat'
import type { HostId } from '../../types/hosts/host'
import type { SessionTab, TabId } from '../../types/tabs/tab'

/** Why the agent cannot work in a tab. Each has a text under `chat.place`. */
export type ChatPlaceObstacle = 'ended' | 'notSaved' | 'notAllowed' | 'private'

/** A tab the agent could work in. */
export interface ChatPlaceOption {
  tabId: TabId
  name: string
  directory: string
  obstacle: ChatPlaceObstacle | null
}

export interface ChatPlace {
  options: ComputedRef<ChatPlaceOption[]>
  /** Where the next message sends the agent, or null for nowhere. */
  current: ComputedRef<ChatPlaceOption | null>
  /** What a message carries about it. */
  address(): Pick<ChatMessage, 'hostId' | 'directory'>
  /** Makes the tab the one an agent gets on its host, which can have more than one. */
  offer(share: ShareService): Promise<void>
}

/**
 * The tab the agent works in: the one in front, unless the user chose another. One that
 * was closed gives way to the one in front.
 *
 * @example const { options, current } = useChatPlace(choice, allowed)
 */
export function useChatPlace(
  choice: Readonly<Ref<ChatPlaceChoice>>,
  allowed: Readonly<Ref<ReadonlySet<HostId>>>,
): ChatPlace {
  const store = useTabStore()
  const directories = useSessionDirectoryStore()
  const access = useTabAccessStore()

  function obstacleIn({ endReason, hostId, sessionId }: SessionTab): ChatPlaceObstacle | null {
    if (endReason) return 'ended'
    if (!hostId) return 'notSaved'
    if (!allowed.value.has(hostId)) return 'notAllowed'
    return access.accessOf(sessionId) === 'private' ? 'private' : null
  }
  const toOption = (tab: SessionTab): ChatPlaceOption => ({
    tabId: tab.tabId,
    name: tab.label || `${tab.user}@${tab.address}`,
    directory: directories.directoryOf(tab.sessionId),
    obstacle: obstacleIn(tab),
  })

  const tab = computed(() => {
    const chosen = choice.value
    if (chosen === 'none') return null
    const picked =
      chosen === 'front' ? null : store.tabs.find(({ tabId }) => tabId === chosen.tabId)
    return picked ?? store.activeTab
  })

  async function offer(share: ShareService): Promise<void> {
    if (!tab.value) return
    try {
      await share.noteShownTab(tab.value.sessionId)
    } catch (error) {
      // The agent gets the tab in front then, and the user sees where it works.
      console.info(JSON.stringify({ event: 'chat_tab_unnoted', reason: String(error) }))
    }
  }

  return {
    options: computed(() => store.tabs.map(toOption)),
    current: computed(() => tab.value && toOption(tab.value)),
    offer,
    address: () => ({
      hostId: tab.value?.hostId ?? '',
      directory: tab.value ? directories.directoryOf(tab.value.sessionId) : '',
    }),
  }
}
