import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, expect, test } from 'vitest'
import { FakeShortcutStorage } from '../../../services/shortcuts/__tests__/FakeShortcutStorage'
import { shortcutStorageKey } from '../../../services/shortcuts/shortcutStorage'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import { useDockerPanelStore } from '../../../stores/docker/useDockerPanelStore'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import { useSystemdPanelStore } from '../../../stores/systemd/useSystemdPanelStore'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabRenameStore } from '../../../stores/tabs/useTabRenameStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { usePanelStore } from '../../../stores/window/usePanelStore'
import { useSidebarStore } from '../../../stores/window/useSidebarStore'
import WindowShortcuts from '../WindowShortcuts.vue'

enableAutoUnmount(afterEach)

/** A window with two tabs, whose chat opens with F4, its Docker with F8 and its services with F9. */
function mountShortcuts() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const terminal = new FakeTerminalService()
  const [first, second] = ['one', 'two'].map((id) =>
    useTabStore().adopt(terminal, liveSession(id, { label: id })),
  )
  mount(WindowShortcuts, {
    global: {
      plugins: [pinia],
      provide: {
        [shortcutStorageKey as symbol]: new FakeShortcutStorage({
          chat: ['F4'],
          docker: ['F8'],
          services: ['F9'],
        }),
        [terminalServiceKey as symbol]: terminal,
      },
    },
  })
  const press = async (key: string, held: KeyboardEventInit = {}) => {
    window.dispatchEvent(new KeyboardEvent('keydown', { key, ...held }))
    await flushPromises()
  }
  return { press, first, second }
}

const ctrl = { ctrlKey: true }
const ctrlShift = { ctrlKey: true, shiftKey: true }

test('opens what the buttons of the window open', async () => {
  const { press } = mountShortcuts()
  await press('P', ctrlShift)
  await press(',', ctrl)
  await press('B', ctrlShift)
  await press('F4')
  expect(usePanelStore().isSearchOpen).toBe(true)
  expect(useSettingsStore().isOpen).toBe(true)
  expect(useSidebarStore().isHidden).toBe(true)
  expect(useChatPanelStore().isOpen).toBe(true)
})

test('opens the chat to dictate', async () => {
  const { press } = mountShortcuts()
  await press('M', ctrlShift)
  const chat = useChatPanelStore()
  expect([chat.isOpen, chat.isDictationWanted]).toEqual([true, true])
})

test('a panel without its service opens with no shortcut', async () => {
  const { press } = mountShortcuts()
  await press('F8')
  await press('F9')
  expect(useDockerPanelStore().isOpen).toBe(false)
  expect(useSystemdPanelStore().isOpen).toBe(false)
})

test('goes from tab to tab, around the ends', async () => {
  const { press, first, second } = mountShortcuts()
  const tabs = useTabStore()
  const shown: (string | null)[] = []
  for (const key of ['PageDown', 'PageDown', 'PageDown', 'PageUp']) {
    await press(key, ctrl)
    shown.push(tabs.activeTabId)
  }
  expect(shown).toEqual([first, second, first, second])
  await press('T', ctrlShift)
  expect(tabs.activeTabId).toBeNull()
  await press('PageUp', ctrl)
  expect(tabs.activeTabId).toBe(second)
})

test('moves what is in front, and the next tab is the next one of the list', async () => {
  const { press, first = '', second = '' } = mountShortcuts()
  const tabs = useTabStore()
  tabs.activate(second)
  await press('PageUp', ctrlShift)
  await press('PageUp', ctrlShift)
  expect(tabs.order).toEqual([second, first])
  await press('PageDown', ctrl)
  expect(tabs.activeTabId).toBe(first)
  useViewTabStore().open({ kind: 'audit' })
  await press('PageUp', ctrlShift)
  expect(tabs.order).toEqual([second, 'audit', first])
})

test('asks for a name where the list shows, and never under a view', async () => {
  const { press, first = '' } = mountShortcuts()
  const tabs = useTabStore()
  const sidebar = useSidebarStore()
  const naming = useTabRenameStore()
  sidebar.isHidden = true
  sidebar.view = 'files'
  await press('R', ctrlShift)
  expect(naming.renamed).toBeNull()
  tabs.activate(first)
  tabs.covered = true
  await press('R', ctrlShift)
  expect(naming.renamed).toBeNull()
  tabs.covered = false
  await press('R', ctrlShift)
  expect([naming.renamed, sidebar.isHidden, sidebar.view]).toEqual([first, false, 'sessions'])
})

test('closes the tab in front, and nothing without one', async () => {
  const { press, first, second } = mountShortcuts()
  const tabs = useTabStore()
  await press('W', ctrlShift)
  expect(tabs.tabs).toHaveLength(2)
  tabs.activate(second ?? '')
  await press('W', ctrlShift)
  expect(tabs.tabs.map((tab) => tab.tabId)).toEqual([first])
})

test('goes to and closes the tabs of the views too, never the session under one', async () => {
  const { press, second } = mountShortcuts()
  const tabs = useTabStore()
  tabs.activate(second ?? '')
  useViewTabStore().open({ kind: 'audit' })
  await press('PageUp', ctrl)
  expect([tabs.activeTabId, tabs.activeViewId]).toEqual([second, null])
  await press('PageDown', ctrl)
  expect(tabs.activeViewId).toBe('audit')
  await press('W', ctrlShift)
  expect([useViewTabStore().views, tabs.tabs.length]).toEqual([[], 2])
})

test('closes the settings before the session that they hide', async () => {
  const { press, first } = mountShortcuts()
  useTabStore().activate(first ?? '')
  await press(',', ctrl)
  await press('W', ctrlShift)
  expect([useSettingsStore().isOpen, useTabStore().tabs.length]).toEqual([false, 2])
})

test('splits to the side, and goes around the terminals beside each other', async () => {
  const { press, first = '', second = '' } = mountShortcuts()
  const tabs = useTabStore()
  const split = useSplitStore()
  tabs.activate(first)
  await press('D', ctrlShift)
  expect(split.isChoosing).toBe(true)
  // Ctrl+Shift+W closes what is in front: the new pane, not the terminal beside it.
  await press('W', ctrlShift)
  expect([split.isChoosing, tabs.tabs.length]).toEqual([false, 2])
  split.place(second, { tabId: first, side: 'right' })
  await press('ArrowLeft', ctrlShift)
  expect(tabs.activeTabId).toBe(first)
  await press('Enter', ctrlShift)
  expect(split.isAlone).toBe(true)
  tabs.covered = true
  await press('ArrowRight', ctrlShift)
  expect(tabs.activeTabId).toBe(first)
})
