import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { FakeAgentPlacesStorage } from '../../../services/chatagents/__tests__/FakeAgentPlacesStorage'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import type { AgentPlaces } from '../../../services/chatagents/agentPlacesStorage'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useChatStore } from '../../../stores/chat/useChatStore'
import { useLastTabsStore } from '../../../stores/lasttabs/useLastTabsStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { useAgentPlaces } from '../useAgentPlaces'

beforeEach(() => setActivePinia(createPinia()))

/** Starts the window with two agents and the tabs "old-web" and "old-db" of the last time. */
function start(places: AgentPlaces) {
  const terminal = new FakeTerminalService()
  const tabs = useTabStore()
  const web = tabs.adopt(terminal, liveSession('s-web'))
  const storage = new FakeAgentPlacesStorage(places)
  const service = new FakeChatAgentsService(new FakeChatService(), [chatAgent(1), chatAgent(2)])
  const scope = effectScope()
  scope.run(() => useAgentPlaces(storage, service))
  const bringTabsBack = async () => {
    useLastTabsStore().names = new Map([['old-web', web]])
    await flushPromises()
  }
  return { storage, service, web, tabs, terminal, bringTabsBack, chats: useChatStore() }
}

test('gives each agent its tab once the tabs are back', async () => {
  const last = new Map([
    [1, { tabId: 'old-web' }],
    [2, { tabId: 'old-db' }],
    [3, { tabId: 'old-web' }],
  ])
  const { chats, web, storage, bringTabsBack } = start(last)
  await flushPromises()
  expect(chats.choices.size).toBe(0)
  expect(storage.places).toBe(last)
  await bringTabsBack()
  // Agent 2 had a tab that did not come back, and there is no agent 3.
  const now = new Map<number, unknown>([
    [1, { tabId: web }],
    [2, 'gone'],
  ])
  expect(chats.choices).toEqual(now)
  expect(storage.places).toEqual(now)
})

test('keeps what is chosen from then on, but no tab that was closed', async () => {
  const { chats, web, tabs, terminal, storage, bringTabsBack } = start(new Map())
  await bringTabsBack()
  chats.choose(1, { tabId: web })
  chats.choose(2, 'none')
  await flushPromises()
  expect(storage.places.get(1)).toEqual({ tabId: web })
  await tabs.close(terminal, web)
  await flushPromises()
  expect([...storage.places]).toEqual([[2, 'none']])
})

test('shows the chat again when it was on screen', async () => {
  const { storage, bringTabsBack } = start(new Map())
  storage.isPanelOpen = true
  await bringTabsBack()
  const panel = useChatPanelStore()
  expect(panel).toMatchObject({ isOpen: true, isFieldWanted: false })
  panel.isOpen = false
  await flushPromises()
  expect(storage.isPanelOpen).toBe(false)
})

test('gives no tabs to a new chat', async () => {
  const { chats, service, storage, bringTabsBack } = start(new Map([[1, 'none']]))
  storage.isPanelOpen = true
  service.reopens = false
  await bringTabsBack()
  expect(useChatPanelStore().isOpen).toBe(false)
  expect(chats.choices.size).toBe(0)
})
