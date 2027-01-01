import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { useChatStore } from '../../../stores/chat/useChatStore'
import { chatServices, mountChat, openTabs } from '../../chat/__tests__/mountChat'

/** The list of earlier chats, one of which had three agents. */
async function mountList(isSeveral = true) {
  openTabs()
  const chat = new FakeChatService()
  chat.summaries = [
    { id: 'team', title: 'Checkout is slow', updatedAt: 2, agents: 3 },
    { id: 'alone', title: 'Backups', updatedAt: 1, agents: 1 },
  ]
  const working = [chatAgent(1), chatAgent(2, { state: 'working' })]
  const agents = new FakeChatAgentsService(chat, isSeveral ? working : [chatAgent(1)], isSeveral)
  const mounted = await mountChat({ ...chatServices(), chat, agents })
  const click = async (name: string) => {
    await mounted.wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  await click('earlier-chats')
  return { ...mounted, agents, click }
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
})

test('tells which chats bring agents back, where there can be several', async () => {
  const { wrapper } = await mountList()
  const rows = wrapper.findAll('[name=open-chat]').map((row) => row.text())
  expect(rows[0]).toContain('3 agents')
  expect(rows[1]).not.toContain('agents')
  wrapper.unmount()
  setActivePinia(createPinia())
  expect((await mountList(false)).wrapper.get('[name=open-chat]').text()).not.toContain('agents')
})

test('says who came back, without a tab, until the user writes', async () => {
  const { wrapper, click, agents, write } = await mountList()
  agents.change({ agents: [chatAgent(1), chatAgent(2), chatAgent(3)], cameBack: [2, 3] })
  await click('open-chat')
  const note = 'Agent 2 and Agent 3 came back with this chat. Nobody works until you write.'
  expect(wrapper.text()).toContain(note)
  expect([...useChatStore().choices]).toEqual([
    [2, 'none'],
    [3, 'none'],
  ])
  await write('Go on')
  agents.change({ cameBack: [] })
  await flushPromises()
  expect(wrapper.text()).not.toContain(note)
})

test('asks before it ends the work of an agent', async () => {
  const { wrapper, click, chat } = await mountList()
  chat.error = new Error('no', { cause: { code: 'chat.agents_working', detail: '' } })
  await click('open-chat')
  expect(wrapper.get('dialog:has([name=keep-agents])').text()).toContain('Agent 2 is still working')
  await click('keep-agents')
  expect(wrapper.find('[name=keep-agents]').exists()).toBe(false)
  expect(wrapper.findAll('[name=open-chat]')).toHaveLength(2)
  await click('open-chat')
  chat.error = null
  await click('confirm-end-agents')
  expect(chat.calls).toContain('openInstead team')
  expect(wrapper.find('[name=open-chat]').exists()).toBe(false)
})
