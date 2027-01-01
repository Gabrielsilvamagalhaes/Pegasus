import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, test } from 'vitest'
import {
  chatItem,
  chatSnapshot,
  FakeChatService,
} from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import type { ChatItem } from '../../../types/chat/chat'
import { chatServices, mountChat, openTabs } from '../../chat/__tests__/mountChat'

const sonnet = { model: 'sonnet', effort: 'high' }

/** Agent 1 in front, with what is in its chat, and agent 2, which it opened. */
async function mountOpened(...items: ChatItem[]) {
  openTabs()
  const chat = new FakeChatService(chatSnapshot({ items }))
  const agents = new FakeChatAgentsService(chat, [
    chatAgent(1),
    chatAgent(2, { title: 'Compare', openedBy: 1, ownEngine: sonnet }),
  ])
  const mounted = await mountChat({ ...chatServices(), chat, agents })
  const click = async (name: string, at = 0) => {
    await mounted.wrapper.findAll(`[name=${name}]`)[at]?.trigger('click')
    await flushPromises()
  }
  const card = () => mounted.wrapper.get('article')
  return { ...mounted, team: agents, click, card }
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
})

describe('an agent that another one opened', () => {
  const opened = chatItem({
    kind: 'opened_agent',
    tool: '2',
    engine: sonnet,
    text: 'Which release?',
  })

  test('shows with its engine and its work, and leads to its chat', async () => {
    const { card, team, click } = await mountOpened(opened)
    expect(card().text()).toBe('Opened Agent 2Sonnet 5.6 · HighWhich release?')
    await click('open-letter-agent')
    expect(team.calls).toEqual(['select 2'])
  })

  test('says while it opens, and when it did not', async () => {
    const { card, chat } = await mountOpened({ ...opened, tool: '', state: 'running' })
    expect(card().text()).toBe('Opening an agentWhich release?')
    chat.change({}, [{ ...opened, tool: '', state: 'failed' }])
    await flushPromises()
    expect(card().text()).toBe('No agent was openedWhich release?')
  })

  test('has an engine of its own, which the user changes for it alone', async () => {
    const { wrapper, click, write, chat, engines, team } = await mountOpened()
    const chip = () => wrapper.get('[name=chat-engine]').text()
    expect(chip()).toBe('Opus 5.6')
    await click('select-agent', 1)
    expect(chip()).toBe('Sonnet 5.6 · High')
    await click('chat-engine')
    await click('chat-model-option', 3)
    expect(chip()).toBe('Haiku 4.5')
    expect(team.calls.at(-1)).toBe('chooseEngine 2 haiku ')
    expect(engines.saved.model).toBe('')
    await write('Go on')
    expect(chat.sent).toMatchObject([{ model: 'haiku', effort: '' }])
    await click('select-agent', 0)
    expect(chip()).toBe('Opus 5.6')
  })

  test('keeps its engine when the new one is refused', async () => {
    const { wrapper, click, team } = await mountOpened()
    await click('select-agent', 1)
    await click('chat-engine')
    team.error = new Error('gone')
    await click('chat-model-option', 3)
    expect(wrapper.get('[name=chat-engine]').text()).toBe('Sonnet 5.6 · High')
  })
})

describe('a message that reached nobody', () => {
  const refused = chatItem({ kind: 'to_agent', tool: '2', state: 'failed', text: 'Check again.' })

  test('says that the user closed the agent, and brings it back', async () => {
    const { card, click, wrapper, team } = await mountOpened(refused)
    team.change({ agents: [chatAgent(1)], closed: [2] })
    await flushPromises()
    expect(card().text()).toContain('Not delivered: you closed Agent 2.')
    expect(wrapper.get('[name=reopen-agent]').text()).toBe('Open Agent 2 again')
    await click('reopen-agent')
    expect(team.calls).toEqual(['reopen 2'])
    expect(wrapper.findAll('.agents li')).toHaveLength(2)
  })

  test('says so for an agent that is not open, and for an open one', async () => {
    const { card, wrapper, team } = await mountOpened(refused)
    expect(card().text()).toContain('Not delivered.')
    team.change({ agents: [chatAgent(1)] })
    await flushPromises()
    expect(card().text()).toContain('Not delivered: Agent 2 is not open.')
    expect(wrapper.find('[name=reopen-agent]').exists()).toBe(false)
  })

  test('is not what one that arrived looks like', async () => {
    const { card } = await mountOpened({ ...refused, state: 'done' })
    expect(card().text()).not.toContain('Not delivered')
  })
})
