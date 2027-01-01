import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { chatServiceKey } from '../../../services/chat/chatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatAgentsServiceKey } from '../../../services/chatagents/chatAgentsService'
import { FakeChatOutcomeService } from '../../../services/chatoutcome/__tests__/FakeChatOutcomeService'
import { chatOutcomeServiceKey } from '../../../services/chatoutcome/chatOutcomeService'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import PanelsMenu from '../../panels/PanelsMenu.vue'
import ChatOutcomeSection from '../ChatOutcomeSection.vue'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const toast = () => document.querySelector('.chat-outcome-toast')

const chatRow = () =>
  [...document.querySelectorAll('[name=toggle-chat] .lines > *')]
    .map((e) => e.textContent)
    .join(' ')

/** The button that leads to the chat and the corner of the window, with two agents. */
async function mountOutcomes() {
  const chat = new FakeChatService()
  const agents = new FakeChatAgentsService(chat, [chatAgent(1), chatAgent(2)])
  const outcomes = new FakeChatOutcomeService()
  const wrapper = mount(
    defineComponent(() => () => [h(PanelsMenu), h(ChatOutcomeSection)]),
    {
      attachTo: document.body,
      global: {
        plugins: [createTranslations()],
        provide: {
          [chatServiceKey as symbol]: chat,
          [chatAgentsServiceKey as symbol]: agents,
          [chatOutcomeServiceKey as symbol]: outcomes,
        },
      },
    },
  )
  await flushPromises()
  const label = () => wrapper.get('[name=open-panels]').attributes('aria-label')
  const press = async (name: string) => {
    document.querySelector<HTMLElement>(`[name=${name}]`)?.click()
    await flushPromises()
  }
  const tell = async (...over: Parameters<FakeChatOutcomeService['tell']>) => {
    outcomes.tell(...over)
    await flushPromises()
  }
  return { agents, outcomes, label, press, tell, panel: useChatPanelStore() }
}

test('tells what finished where, and marks the chat until it is opened', async () => {
  const { label, press, tell, panel } = await mountOutcomes()
  expect(label()).toBe('Panels')
  await tell()
  expect(toast()?.textContent).toContain('The agent finished on web-1')
  expect(toast()?.textContent).toContain('Why is the disk full?')
  await press('dismiss-outcome')
  expect(toast()).toBeNull()
  expect(label()).toBe('Panels, 1 new answer')
  await press('open-panels')
  expect(chatRow()).toBe('Chat New answer')
  await press('toggle-chat')
  expect(panel.isOpen).toBe(true)
  expect(label()).toBe('Panels')
})

test('opens the chat of the agent it tells of', async () => {
  const { agents, press, tell, panel, label } = await mountOutcomes()
  await tell({ agent: 2, isOneOfSeveral: true, hostName: '' })
  expect(toast()?.textContent).toContain('Agent 2 finished')
  await press('open-outcome')
  expect(agents.calls).toEqual(['select 2'])
  expect(panel.isOpen).toBe(true)
  expect(toast()).toBeNull()
  expect(label()).toBe('Panels')
})

test('says why an agent could not finish, and that agents wait', async () => {
  const { press, tell } = await mountOutcomes()
  await tell({ kind: 'failed', failure: { kind: 'limit_reached', detail: '' } })
  expect(toast()?.textContent).toContain('The agent could not finish on web-1')
  expect(toast()?.textContent).toContain('The limit of your plan is reached.')
  await press('open-panels')
  expect(chatRow()).toBe('Chat The agent could not finish')
  await press('close-panels-menu')
  await tell({ kind: 'paused', isOneOfSeveral: true })
  expect(toast()?.textContent).toContain('The agents wait for you to let them go on')
})

test('says nothing over an open chat, and marks only an agent that is not in front', async () => {
  const { tell, panel, label } = await mountOutcomes()
  panel.show()
  await flushPromises()
  await tell({ agent: 1 })
  await tell({ agent: 2, kind: 'paused' })
  expect(label()).toBe('Panels')
  await tell({ agent: 2 })
  expect(toast()).toBeNull()
  expect(label()).toBe('Panels, 1 new answer')
})

test('only marks what the desktop told, whose notification leads to the chat', async () => {
  const { outcomes, tell, label, panel, agents } = await mountOutcomes()
  await tell({ agent: 2, isOnDesktop: true })
  expect(toast()).toBeNull()
  expect(label()).toBe('Panels, 1 new answer')
  outcomes.want(2)
  await flushPromises()
  expect(agents.calls).toEqual(['select 2'])
  expect(panel.isOpen).toBe(true)
  expect(label()).toBe('Panels')
})

test('an agent that is closed has no answer to read', async () => {
  const { agents, tell, label } = await mountOutcomes()
  await tell({ agent: 2 })
  agents.change({ agents: [chatAgent(1)] })
  await flushPromises()
  expect(label()).toBe('Panels')
})

test('an agent that came back with an earlier chat has no answer of the one before it', async () => {
  const { agents, tell, label } = await mountOutcomes()
  await tell({ agent: 2 })
  agents.change({ agents: [chatAgent(1), chatAgent(2)], cameBack: [2] })
  await flushPromises()
  expect(label()).toBe('Panels')
})
