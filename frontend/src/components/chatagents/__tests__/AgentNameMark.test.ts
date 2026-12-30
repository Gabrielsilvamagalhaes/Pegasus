import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatAgentsServiceKey } from '../../../services/chatagents/chatAgentsService'
import { openTabs } from '../../chat/__tests__/mountChat'
import AgentNameMark from '../AgentNameMark.vue'

beforeEach(() => setActivePinia(createPinia()))

async function textIn(isSeveral: boolean, sessions: string[]) {
  const [tab] = openTabs().tabs.tabs
  if (!tab) throw new Error('no tab')
  const agents = [chatAgent(1), chatAgent(2, { sessions })]
  const service = new FakeChatAgentsService(new FakeChatService(), agents, isSeveral)
  const wrapper = mount(AgentNameMark, {
    props: { tab },
    global: {
      plugins: [createTranslations()],
      provide: { [chatAgentsServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  return wrapper.text()
}

test('names the agent that works in the tab', async () => {
  expect(await textIn(true, ['s-web'])).toBe('Agent 2')
})

test('stays quiet elsewhere, and without several agents', async () => {
  expect(await textIn(true, ['s-db'])).toBe('')
  expect(await textIn(false, ['s-web'])).toBe('')
})
