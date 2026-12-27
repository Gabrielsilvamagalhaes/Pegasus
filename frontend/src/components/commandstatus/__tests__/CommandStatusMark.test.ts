import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeCommandStatusService } from '../../../services/commandstatus/__tests__/FakeCommandStatusService'
import { commandStatusServiceKey } from '../../../services/commandstatus/commandStatusService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'

/** The window with a tab of the user and one of the agent. */
async function mountTabs() {
  const { terminal, provide } = terminalFakes()
  const status = new FakeCommandStatusService()
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(
    defineComponent(() => () => [h(TabBar), h(TerminalWorkspace)]),
    {
      global: {
        plugins: [pinia, createTranslations()],
        provide: { ...provide, [commandStatusServiceKey as symbol]: status },
      },
    },
  )
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('mine'))
  const agents = tabs.adopt(terminal, liveSession('agents', { opener: 'agent' }))
  await flushPromises()
  const marked = () =>
    wrapper.findAll('[data-tab]').map((tab) => tab.text().includes('Needs input?'))
  return { terminal, status, tabs, agents, marked }
}

test('marks the tab whose command may wait, for as long as it does', async () => {
  const { status, marked } = await mountTabs()
  expect(marked()).toEqual([false, false])
  status.change({ sessionId: 'agents', waiting: true })
  await flushPromises()
  expect(marked()).toEqual([false, true])
  status.change({ sessionId: 'agents', waiting: false })
  await flushPromises()
  expect(marked()).toEqual([false, false])
})

test('the mark leaves with the session, and does not come back with another', async () => {
  const { terminal, status, tabs, agents, marked } = await mountTabs()
  status.change({ sessionId: 'agents', waiting: true })
  terminal.end('connection_lost', 'agents')
  await flushPromises()
  expect(marked()).toEqual([false, false])
  tabs.replaceSession(terminal, agents, liveSession('again', { opener: 'agent' }))
  await flushPromises()
  expect(marked()).toEqual([false, false])
})
