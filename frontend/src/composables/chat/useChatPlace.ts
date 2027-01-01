import { type ComputedRef, computed, type Ref } from 'vue'
import type { ChatPlaceChoice } from '../../stores/chat/useChatStore'
import { useTabAccessStore } from '../../stores/share/useTabAccessStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import type { ChatMessage } from '../../types/chat/chat'
import type { ChatEngine } from '../../types/chat/chatEngine'
import type { HostId } from '../../types/hosts/host'
import type { SessionTab, TabId } from '../../types/tabs/tab'

/** Why the agent cannot work in a tab. Each has a text under `chat.place`. */
export type ChatPlaceObstacle = 'ended' | 'waiting' | 'notSaved' | 'notAllowed' | 'private'

/** A tab the agent could work in. */
export interface ChatPlaceOption {
  tabId: TabId
  /** Null for a tab of a host that is not saved. */
  hostId: HostId | null
  name: string
  directory: string
  obstacle: ChatPlaceObstacle | null
}

export interface ChatPlace {
  options: ComputedRef<ChatPlaceOption[]>
  /** Where the next message sends the agent, or null for nowhere. */
  current: ComputedRef<ChatPlaceOption | null>
  /** What a message carries about it. */
  address(): Omit<ChatMessage, 'text' | 'attachments' | keyof ChatEngine>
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

  function obstacleIn({
    endReason,
    waiting,
    hostId,
    sessionId,
  }: SessionTab): ChatPlaceObstacle | null {
    if (waiting) return 'waiting'
    if (endReason) return 'ended'
    if (!hostId) return 'notSaved'
    if (!allowed.value.has(hostId)) return 'notAllowed'
    return access.accessOf(sessionId) === 'private' ? 'private' : null
  }
  const toOption = (tab: SessionTab): ChatPlaceOption => ({
    tabId: tab.tabId,
    hostId: tab.hostId || null,
    name: tab.label || `${tab.user}@${tab.address}`,
    directory: directories.directoryOf(tab.sessionId),
    obstacle: obstacleIn(tab),
  })

  const tab = computed(() => {
    const chosen = choice.value
    if (chosen === 'none' || chosen === 'gone') return null
    const picked =
      chosen === 'front' ? null : store.tabs.find(({ tabId }) => tabId === chosen.tabId)
    return picked ?? store.activeTab
  })

  return {
    options: computed(() => store.tabs.map(toOption)),
    current: computed(() => tab.value && toOption(tab.value)),
    address: () => ({
      hostId: tab.value?.hostId ?? '',
      directory: tab.value ? directories.directoryOf(tab.value.sessionId) : '',
      sessionId: tab.value?.sessionId ?? '',
    }),
  }
}
