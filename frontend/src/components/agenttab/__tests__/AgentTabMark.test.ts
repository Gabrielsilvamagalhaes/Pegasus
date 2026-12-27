import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeAgentTabService } from '../../../services/agenttab/__tests__/FakeAgentTabService'
import { agentTabServiceKey } from '../../../services/agenttab/agentTabService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'

/** The tabs as the window mounts them, one of the user before one of the agent. */
async function mountTabs() {
  const { terminal, screens, provide } = terminalFakes()
  const agentTabs = new FakeAgentTabService()
  const pinia = createPinia()
  setActivePinia(pinia)
  const window = defineComponent(() => () => [h(TabBar), h(TerminalWorkspace)])
  const wrapper = mount(window, {
    global: {
      plugins: [pinia, createTranslations()],
      provide: { ...provide, [agentTabServiceKey as symbol]: agentTabs },
    },
    attachTo: document.body,
  })
  const tabs = useTabStore()
  const mine = tabs.adopt(terminal, liveSession('mine', { label: 'web-1' }))
  const agents = tabs.adopt(terminal, liveSession('agents', { label: 'web-1', opener: 'agent' }))
  await flushPromises()
  const texts = () => wrapper.findAll('[data-tab]').map((tab) => tab.text())
  const closeByAgent = async () => {
    terminal.end('closed', 'agents')
    agentTabs.closeByAgent('agents')
    await flushPromises()
  }
  return { terminal, screens, wrapper, tabs, mine, agents, texts, closeByAgent }
}

test('marks the tab of the agent and not the one of the user', async () => {
  const { wrapper, texts } = await mountTabs()
  expect(texts().map((text) => text.includes('Agent'))).toEqual([false, true])
  expect(wrapper.findAll('.agent-mark')).toHaveLength(1)
})

test('the tab goes away when the agent closes its session', async () => {
  const { tabs, mine, screens, texts, closeByAgent } = await mountTabs()
  tabs.activate(mine)
  await flushPromises()
  await closeByAgent()
  expect(texts()).toHaveLength(1)
  expect(texts()[0]).not.toContain('Agent')
  expect(tabs.activeTabId).toBe(mine)
  expect(screens[0]?.focused).toBe(true)
})

// The agent chooses the moment, so what the user is typing in its tab, maybe a
// password, must not reach the shell of another host.
test('no other terminal gets the keyboard when the agent closes the tab in use', async () => {
  const { tabs, mine, agents, screens, wrapper, closeByAgent } = await mountTabs()
  tabs.activate(agents)
  await flushPromises()
  expect(screens.map((screen) => screen.focused)).toEqual([false, true])
  await closeByAgent()
  tabs.covered = true
  await flushPromises()
  tabs.covered = false
  await flushPromises()
  expect(tabs.tabs.map((tab) => tab.tabId)).toEqual([mine])
  expect(screens[0]?.focused).toBe(false)
  expect(document.activeElement).toBe(document.body)
  await wrapper.get('[name=activate-tab]').trigger('click')
  await flushPromises()
  expect(screens[0]?.focused).toBe(true)
})

test('the tab stays, still marked, when its session ends in another way', async () => {
  const { terminal, texts } = await mountTabs()
  terminal.end('connection_lost', 'agents')
  await flushPromises()
  expect(texts()[1]).toContain('Agent')
})
