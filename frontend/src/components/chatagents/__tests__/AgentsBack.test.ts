import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, test } from 'vitest'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { useChatStore } from '../../../stores/chat/useChatStore'
import type { ChatAgent } from '../../../types/chatagents/chatAgent'
import { chatServices, mountChat, openTabs } from '../../chat/__tests__/mountChat'

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
})

/** The chat as Pegasus opens with it, with agents that have work left. */
async function mountResting(agents: ChatAgent[], isSeveral = true) {
  openTabs()
  const chat = new FakeChatService()
  const team = new FakeChatAgentsService(chat, agents, isSeveral)
  team.change({ isResting: true })
  const mounted = await mountChat({ ...chatServices(), chat, agents: team })
  const strip = () => mounted.wrapper.find('section:has([name=let-resting-agents-go-on])')
  const click = async (name: string) => {
    await mounted.wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  return { ...mounted, team, strip, click }
}
const cutOff = (number: number) => chatAgent(number, { title: 'Build it', state: 'cut_off' })

describe('agents that were cut off when Pegasus closed', () => {
  test('go on when the user says so', async () => {
    const { wrapper, team, strip, click } = await mountResting([chatAgent(1), cutOff(3)])
    expect(wrapper.get('.agents').text()).toContain('Cut off when Pegasus closed')
    expect(strip().get('[role=status]').text()).toBe(
      'Agent 3 was cut off when Pegasus closed. Nothing runs until you say so.',
    )
    expect(strip().text()).toContain('Let it go on')
    expect(team.calls).toEqual([])
    await click('let-resting-agents-go-on')
    expect(team.calls).toEqual(['letGoOn'])
    expect(strip().exists()).toBe(false)
  })

  test('are named together', async () => {
    const { strip } = await mountResting([cutOff(1), chatAgent(2), cutOff(3)])
    expect(strip().text()).toContain('Agent 1 and Agent 3 were cut off')
    expect(strip().text()).toContain('Let them go on')
  })

  test('have no number when there is only one agent', async () => {
    const { wrapper, strip } = await mountResting([cutOff(1)], false)
    expect(strip().text()).toContain('The agent was cut off when Pegasus closed.')
    expect(wrapper.get('[name=let-resting-agents-go-on]').text()).toBe('Go on')
  })

  test('wait on without a word when the user does not want to hear of it', async () => {
    const { team, strip, click } = await mountResting([cutOff(1)])
    await click('dismiss-resting-agents')
    expect(strip().exists()).toBe(false)
    expect(team.calls).toEqual([])
  })

  test('say why they could not go on', async () => {
    const { wrapper, team, strip, click } = await mountResting([cutOff(1)])
    team.error = new Error('no', { cause: { code: 'chat.blocked', detail: '' } })
    await click('let-resting-agents-go-on')
    expect(strip().exists()).toBe(true)
    expect(wrapper.get('.failure').text()).not.toBe('')
  })
})

test('messages that did not arrive wait for the user as well', async () => {
  const { strip } = await mountResting([chatAgent(1), chatAgent(2, { state: 'paused' })])
  expect(strip().text()).toContain('Pegasus closed before the agents were done.')
  expect(strip().text()).toContain('Let them go on')
})

test('an agent whose tab did not come back has none until the user chooses', async () => {
  const { wrapper, chat, write } = await mountResting([cutOff(1)])
  useChatStore().choose(1, 'gone')
  await flushPromises()
  expect(wrapper.get('[name=chat-tab]').text()).toBe('Choose a tab')
  await write('Go on')
  expect(chat.sent.at(-1)).toMatchObject({ hostId: '', sessionId: '' })
})
