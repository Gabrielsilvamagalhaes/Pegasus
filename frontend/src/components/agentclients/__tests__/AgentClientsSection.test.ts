import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  agentClient,
  FakeAgentClientsService,
} from '../../../services/agentclients/__tests__/FakeAgentClientsService'
import { agentClientsServiceKey } from '../../../services/agentclients/agentClientsService'
import AgentClientsSection from '../AgentClientsSection.vue'

afterEach(() => {
  document.body.innerHTML = ''
})

async function mountSection(service?: FakeAgentClientsService) {
  const wrapper = mount(AgentClientsSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: service ? { [agentClientsServiceKey as symbol]: service } : {},
    },
  })
  await flushPromises()
  return { wrapper, toggle: () => wrapper.get('[name=toggle-agent-clients]') }
}

test('counts the connected agents as they come and go', async () => {
  const service = new FakeAgentClientsService()
  const { toggle } = await mountSection(service)
  expect(toggle().text()).toBe('Connected agents: 0')
  service.change([agentClient(), agentClient({ id: 'other' })])
  await flushPromises()
  expect(toggle().text()).toBe('Connected agents: 2')
  service.change([agentClient()])
  await flushPromises()
  expect(toggle().text()).toBe('Connected agents: 1')
})

test('lists since when each agent is connected and how many sessions it has', async () => {
  const connectedAt = 1798362000000
  const service = new FakeAgentClientsService([
    agentClient({ connectedAt, sessions: 1 }),
    agentClient({ id: 'second', sessions: 3 }),
    agentClient({ id: 'third' }),
  ])
  const { wrapper, toggle } = await mountSection(service)
  await toggle().trigger('click')
  const since = `Connected since ${new Date(connectedAt).toLocaleString()}`
  expect(wrapper.get('[data-agent-client=K7Q2ABCDWXYZ]').text()).toContain('Agent K7Q2ABCD')
  expect(wrapper.get('[data-agent-client=K7Q2ABCDWXYZ] [data-field=since]').text()).toBe(since)
  const sessions = wrapper.findAll('[data-field=sessions]').map((field) => field.text())
  expect(sessions).toEqual(['1 open session', '3 open sessions', 'No open sessions'])
  service.change([])
  await flushPromises()
  expect(wrapper.text()).toContain('No agent is connected.')
  expect(wrapper.text()).toContain('its tabs stay open for you')
})

test('an agent that connects neither opens the list nor takes the focus', async () => {
  const service = new FakeAgentClientsService()
  const { wrapper } = await mountSection(service)
  const field = document.body.appendChild(document.createElement('input'))
  field.focus()
  service.change([agentClient()])
  await flushPromises()
  expect(document.activeElement).toBe(field)
  expect(wrapper.find('section').exists()).toBe(false)
})

test('a window without the service shows nothing', async () => {
  const { wrapper } = await mountSection()
  expect(wrapper.find('button').exists()).toBe(false)
})
