import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, test } from 'vitest'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import {
  chatItem,
  chatSnapshot,
  FakeChatService,
} from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatOutcome } from '../../../services/chatoutcome/__tests__/FakeChatOutcomeService'
import { useChatOutcomeStore } from '../../../stores/chatoutcome/useChatOutcomeStore'
import { chatServices, mountChat, openTabs } from '../../chat/__tests__/mountChat'

const three = () => [
  chatAgent(1, { title: 'Checkout is slow', state: 'waiting', waitsFor: [2, 3] }),
  chatAgent(2, { title: 'Compare the servers', state: 'done' }),
  chatAgent(3, { title: 'Try the fix', state: 'working', sessions: ['s-db'] }),
]

async function mountTeam(agents = three(), chat = new FakeChatService()) {
  openTabs()
  const team = new FakeChatAgentsService(chat, agents)
  const mounted = await mountChat({ ...chatServices(), chat, agents: team })
  const rows = () => mounted.wrapper.findAll('.agents li')
  const click = async (name: string, at = 0) => {
    await mounted.wrapper.findAll(`[name=${name}]`)[at]?.trigger('click')
    await flushPromises()
  }
  return { ...mounted, team, rows, click }
}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
})

test('one agent looks as if there were no others to have', async () => {
  const chat = new FakeChatService()
  const agents = new FakeChatAgentsService(chat, [chatAgent(1)], false)
  const { wrapper } = await mountChat({ ...chatServices(), chat, agents })
  expect(wrapper.find('.agents').exists()).toBe(false)
  expect(wrapper.find('[name=toggle-agents-bar]').exists()).toBe(false)
  expect(wrapper.text()).toContain('Ask about the server in the tab below.')
})

test('lists the agents with their work and state', async () => {
  const { rows } = await mountTeam()
  expect(rows().map((row) => row.text())).toEqual([
    'Agent 1Waits for Agent 2 and Agent 3Checkout is slowOpus 5.6',
    'Agent 2DoneCompare the serversOpus 5.6',
    'Agent 3WorkingTry the fixOpus 5.6',
  ])
  expect(rows()[0]?.get('[name=select-agent]').attributes('aria-current')).toBe('true')
})

test('an answer nobody looked at stands out until its agent is in front', async () => {
  const { wrapper, rows, click } = await mountTeam()
  useChatOutcomeStore().add(chatOutcome({ agent: 2 }))
  await flushPromises()
  expect(rows()[1]?.get('.answer').text()).toBe('New answer')
  await click('toggle-agents-bar')
  const button = wrapper.get('[name=toggle-agents-bar]')
  expect(button.attributes('aria-label')).toBe('Show the agents bar: Agent 2 has a new answer')
  expect(button.find('.dot.answer').exists()).toBe(true)
  useChatOutcomeStore().read(2)
  await click('toggle-agents-bar')
  expect(rows()[1]?.text()).toContain('Done')
})

describe('going to another agent', () => {
  test('shows its chat, and brings back what was typed for the first one', async () => {
    const { wrapper, field, click, chat } = await mountTeam()
    await field().setValue('half a sentence')
    await click('select-agent', 1)
    expect(field().element.value).toBe('')
    expect(field().attributes('placeholder')).toBe('Message to Agent 2')
    chat.change({}, [chatItem({ text: 'It is commit 8c41f7e.' })])
    await flushPromises()
    expect(wrapper.get('[role=log]').text()).toContain('8c41f7e')
    await click('select-agent', 0)
    expect(field().element.value).toBe('half a sentence')
    expect(wrapper.get('[role=log]').text()).not.toContain('8c41f7e')
  })

  test('opens from a message that agents sent each other', async () => {
    const chat = new FakeChatService(
      chatSnapshot({
        items: [
          chatItem({ position: 0, kind: 'to_agent', tool: '2', text: 'How long there?' }),
          chatItem({ position: 1, kind: 'from_agent', tool: '4', text: 'I am closed.' }),
          chatItem({ position: 2, kind: 'from_agent', tool: '', text: 'Agent 4 is closed.' }),
        ],
      }),
    )
    const { wrapper, team, click } = await mountTeam(three(), chat)
    expect(wrapper.findAll('article h3').map((heading) => heading.text())).toEqual([
      'To Agent 2',
      'From Agent 4',
      'From Pegasus',
    ])
    expect(wrapper.findAll('[name=open-letter-agent]')).toHaveLength(1)
    await click('open-letter-agent')
    expect(team.calls).toEqual(['select 2'])
  })
})

test('opens an agent until there are as many as there can be', async () => {
  const { wrapper, rows, click } = await mountTeam()
  await click('open-agent')
  expect(rows()).toHaveLength(4)
  expect(wrapper.find('[name=open-agent]').exists()).toBe(false)
  expect(wrapper.get('.limit').text()).toBe('4 is the limit')
  expect(wrapper.get('[role=log]').text()).toContain(
    'It can write to Agent 1, Agent 2, and Agent 3',
  )
})

describe('closing an agent', () => {
  test('that is done asks nothing', async () => {
    const { rows, click } = await mountTeam()
    await click('select-agent', 1)
    await click('close-agent')
    expect(rows()).toHaveLength(2)
  })

  test('that works asks first', async () => {
    const { wrapper, team, rows, click } = await mountTeam()
    await click('close-agent')
    expect(wrapper.get('dialog:has([name=keep-agent])').text()).toContain('Close Agent 1?')
    await click('keep-agent')
    expect(wrapper.find('[name=keep-agent]').exists()).toBe(false)
    expect(team.calls).toEqual([])
    await click('close-agent')
    await click('confirm-close-agent')
    expect(rows()).toHaveLength(2)
  })

  test('is not offered for the only one', async () => {
    const { wrapper } = await mountTeam([chatAgent(1)])
    expect(wrapper.find('[name=close-agent]').exists()).toBe(false)
  })
})

describe('the bar', () => {
  test('fits in one line, with the rest in the names of the buttons', async () => {
    const { wrapper, click, rows } = await mountTeam()
    await click('agents-bar-look')
    expect(wrapper.get('[role=menu]').text()).toContain('Full list')
    await click('chat-mode-option', 1)
    expect(wrapper.find('[role=menu]').exists()).toBe(false)
    expect(rows().map((row) => row.text())).toEqual(['Agent 1', 'Agent 2', 'Agent 3'])
    expect(rows()[1]?.get('button').attributes('aria-label')).toBe(
      'Agent 2: Compare the servers. Done. Opus 5.6',
    )
  })

  test('hides, and calls when another agent needs the user', async () => {
    const { wrapper, click, approvals } = await mountTeam()
    const toggle = () => wrapper.get('[name=toggle-agents-bar]')
    await click('toggle-agents-bar')
    expect(wrapper.find('.agents').exists()).toBe(false)
    expect(toggle().attributes('aria-label')).toBe('Show the agents bar')
    approvals.ask(approvalRequest('make', { sessionId: 's-db' }))
    await flushPromises()
    expect(toggle().attributes('aria-label')).toBe(
      'Show the agents bar: Agent 3 needs your approval',
    )
    await click('toggle-agents-bar')
    expect(wrapper.get('.agents').text()).toContain('Needs your approval')
  })
})

test('waits for the user after many messages between agents', async () => {
  const { wrapper, team, click } = await mountTeam()
  team.change({ isPaused: true })
  await flushPromises()
  expect(wrapper.get('[role=log]').text()).toContain('sent each other 20 messages')
  await click('let-agents-go-on')
  expect(wrapper.find('[name=let-agents-go-on]').exists()).toBe(false)
})

test('says why an agent did not open', async () => {
  const { wrapper, team, click } = await mountTeam()
  team.error = new Error('no', { cause: { code: 'chat.too_many_agents', detail: '' } })
  await click('open-agent')
  expect(wrapper.text()).toContain('There is no room for another agent.')
})

test('trying again does not repeat what another agent asked as the user', async () => {
  const items = [
    chatItem({ position: 0, kind: 'user', text: 'Help Agent 1' }),
    chatItem({ position: 1, kind: 'from_agent', tool: '1', text: 'Time it' }),
  ]
  const failure = { kind: 'overloaded', detail: '' } as const
  const chat = new FakeChatService(chatSnapshot({ items, failure }))
  const { wrapper } = await mountTeam(three(), chat)
  const retry = wrapper.findAll('button').find((button) => button.text() === 'Try again')
  await retry?.trigger('click')
  expect(chat.sent[0]?.text).toBe('Go on.')
})
