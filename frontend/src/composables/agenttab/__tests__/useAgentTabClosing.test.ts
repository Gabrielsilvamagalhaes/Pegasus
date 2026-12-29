import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeAgentTabService } from '../../../services/agenttab/__tests__/FakeAgentTabService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { useAgentTabClosing } from '../useAgentTabClosing'

beforeEach(() => setActivePinia(createPinia()))

function followTab() {
  const terminal = new FakeTerminalService()
  const agentTabs = new FakeAgentTabService()
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('a', { opener: 'agent' }))
  const scope = effectScope()
  scope.run(() => useAgentTabClosing(agentTabs, () => tabs.tabs[0] as SessionTab))
  return { terminal, agentTabs, tabs, scope }
}

test('closes the tab of the session the agent closed, and no other', () => {
  const { agentTabs, tabs } = followTab()
  agentTabs.closeByAgent('b')
  expect(tabs.tabs).toHaveLength(1)
  agentTabs.closeByAgent('a')
  expect(tabs.tabs).toHaveLength(0)
})

test('spares a tab that shows another session by now', () => {
  const { terminal, agentTabs, tabs } = followTab()
  tabs.replaceSession(terminal, 'tab-1', liveSession('next'))
  agentTabs.closeByAgent('a')
  expect(tabs.tabs.map((tab) => tab.sessionId)).toEqual(['next'])
})

test('stops listening with its scope', () => {
  const { agentTabs, scope } = followTab()
  expect(agentTabs.listening).toBe(1)
  scope.stop()
  expect(agentTabs.listening).toBe(0)
})

test('spares a tab with a file that is not saved', () => {
  const { agentTabs, tabs } = followTab()
  useOpenFilesStore().add('tab-1', '/etc/hosts').isChanged = true
  agentTabs.closeByAgent('a')
  expect(tabs.tabs).toHaveLength(1)
})
