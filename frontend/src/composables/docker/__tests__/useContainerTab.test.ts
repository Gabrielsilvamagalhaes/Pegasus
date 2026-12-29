import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeDockerService } from '../../../services/docker/__tests__/FakeDockerService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useDockerPanelStore } from '../../../stores/docker/useDockerPanelStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useTerminalSizeStore } from '../../../stores/terminal/useTerminalSizeStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { useContainerTab } from '../useContainerTab'

beforeEach(() => setActivePinia(createPinia()))

const redis = { id: 'id-redis', name: 'redis' } as never

/** A window that is narrow or wide. */
function fakeWindow(isNarrow: boolean): Window {
  const target = new EventTarget()
  return Object.assign(target, { matchMedia: () => ({ matches: isNarrow }) }) as never
}

function setUp(isNarrow = false) {
  const tabs = useTabStore()
  const panel = useDockerPanelStore()
  panel.toggle()
  const terminal = new FakeTerminalService()
  const tabId = tabs.adopt(terminal, liveSession('s-web', { label: 'web-1' }))
  tabs.activate(tabId)
  const server = tabs.tabs[0] as SessionTab
  const target = fakeWindow(isNarrow)
  const docker = new FakeDockerService()
  const openTab = useContainerTab(docker, terminal, () => server, target)
  return { tabs, panel, docker, openTab }
}

test('the tab shows itself, and a narrow window makes room for it', async () => {
  const { tabs, panel, openTab } = setUp(true)
  await openTab('shell', redis)
  expect(tabs.activeTab?.sessionId).toBe('shell-of-redis')
  expect(panel.isOpen).toBe(false)
})

test('beside a wide terminal the panel stays', async () => {
  const { panel, docker, openTab } = setUp()
  useTerminalSizeStore().note({ columns: 65, rows: 38 })
  await openTab('logs', redis)
  expect(panel.isOpen).toBe(true)
  // "docker exec" misses a size that is sent while it starts.
  expect(docker.openedSize).toEqual({ columns: 65, rows: 38 })
})

test('it stays behind when the user went on to something else', async () => {
  const { tabs, openTab } = setUp()
  const opening = openTab('shell', redis)
  tabs.showNewConnection()
  await opening
  expect(tabs.activeTab).toBeNull()
  expect(tabs.tabs).toHaveLength(2)
})
