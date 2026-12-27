import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeAgentTabService } from '../../../services/agenttab/__tests__/FakeAgentTabService'
import { agentTabServiceKey } from '../../../services/agenttab/agentTabService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'

/** The tab bar as the window mounts it, with one tab of each opener. */
async function mountTabs() {
  const { terminal, provide } = terminalFakes()
  const agentTabs = new FakeAgentTabService()
  const wrapper = mount(TabBar, {
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: { ...provide, [agentTabServiceKey as symbol]: agentTabs },
    },
  })
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('mine', { label: 'web-1' }))
  tabs.adopt(terminal, liveSession('agents', { label: 'web-1', opener: 'agent' }))
  await flushPromises()
  const texts = () => wrapper.findAll('[data-tab]').map((tab) => tab.text())
  return { terminal, agentTabs, wrapper, texts }
}

test('marks the tab of the agent and not the one of the user', async () => {
  const { wrapper, texts } = await mountTabs()
  expect(texts().map((text) => text.includes('Agent'))).toEqual([false, true])
  expect(wrapper.findAll('.agent-mark')).toHaveLength(1)
})

test('the tab goes away when the agent closes its session', async () => {
  const { terminal, agentTabs, texts } = await mountTabs()
  terminal.end('closed', 'agents')
  agentTabs.closeByAgent('agents')
  await flushPromises()
  expect(texts()).toHaveLength(1)
  expect(texts()[0]).not.toContain('Agent')
})

test('the tab stays, still marked, when its session ends in another way', async () => {
  const { terminal, texts } = await mountTabs()
  terminal.end('connection_lost', 'agents')
  await flushPromises()
  expect(texts()[1]).toContain('Agent')
})
