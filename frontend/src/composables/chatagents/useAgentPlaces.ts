import { type Ref, ref, watch, watchEffect } from 'vue'
import type { AgentPlaces, AgentPlacesStorage } from '../../services/chatagents/agentPlacesStorage'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { type ChatPlaceChoice, useChatStore } from '../../stores/chat/useChatStore'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import type { TabId } from '../../types/tabs/tab'

/** The agents that came back, which are none when the user turned that off. */
async function agentsBack(service: ChatAgentsService): Promise<ChatAgentNumber[]> {
  try {
    if (!(await service.reopensChat())) return []
    return (await service.status()).agents.map(({ number }) => number)
  } catch (error) {
    console.info(JSON.stringify({ event: 'chat_places_not_restored', reason: String(error) }))
    return []
  }
}

/** The tab by the name it has now. An agent never goes on in another one by itself. */
function choiceNow(choice: ChatPlaceChoice, names: ReadonlyMap<TabId, TabId>): ChatPlaceChoice {
  if (typeof choice !== 'object') return choice
  const tabId = names.get(choice.tabId)
  return tabId === undefined ? 'gone' : { tabId }
}

/** Keeps the choices. A tab that was closed meanwhile gave way to the one in front. */
function useAgentPlacesKeeping(storage: AgentPlacesStorage, isReady: Ref<boolean>): void {
  const chats = useChatStore()
  const store = useTabStore()
  const panel = useChatPanelStore()
  const isOpen = (choice: ChatPlaceChoice) =>
    typeof choice !== 'object' || store.tabs.some(({ tabId }) => tabId === choice.tabId)
  watchEffect(() => {
    if (!isReady.value) return
    const places: AgentPlaces = new Map([...chats.choices].filter(([, choice]) => isOpen(choice)))
    storage.save(places)
  })
  watchEffect(() => {
    if (isReady.value) storage.notePanelOpen(panel.isOpen)
  })
}

/**
 * Gives each agent of the chat that came back the tab it had, once the tabs are back, shows
 * the chat again if it was on screen, and keeps both for the next time. One whose tab did not come back has none until the user
 * chooses. Mounted once.
 *
 * @example useAgentPlaces(storage, service)
 */
export function useAgentPlaces(storage: AgentPlacesStorage, service: ChatAgentsService): void {
  const chats = useChatStore()
  const lastTabs = useLastTabsStore()
  const panel = useChatPanelStore()
  const isReady = ref(false)

  async function bringBack(names: ReadonlyMap<TabId, TabId>): Promise<void> {
    const places = storage.load()
    const agents = await agentsBack(service)
    // Without the focus, which is of the terminal in front.
    if (agents.length > 0 && storage.wasPanelOpen()) panel.isOpen = true
    for (const number of agents) {
      const choice = places.get(number)
      // What the user chose meanwhile counts.
      if (choice && !chats.choices.has(number)) chats.choose(number, choiceNow(choice, names))
    }
    isReady.value = true
  }
  const stopWaiting = watch(
    () => lastTabs.names,
    (names) => {
      if (!names) return
      void bringBack(names)
      queueMicrotask(() => stopWaiting())
    },
    { immediate: true },
  )
  useAgentPlacesKeeping(storage, isReady)
}
