import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import ApprovalSection from '../ApprovalSection.vue'

/** The tab of the user is on screen, and the agent has two others. */
async function mountWindow() {
  const approvals = new FakeApprovalService([approvalRequest('ls', { sessionId: 'a' })])
  const { terminal, provide } = terminalFakes()
  const pinia = createPinia()
  setActivePinia(pinia)
  const services = { ...provide, [approvalServiceKey as symbol]: approvals }
  const wrapper = mount(
    defineComponent(() => () => [h(ApprovalSection), h(TabBar)]),
    {
      global: { plugins: [pinia, createTranslations()], provide: services },
      attachTo: document.body,
    },
  )
  const tabs = useTabStore()
  tabs.activate(tabs.adopt(terminal, liveSession('mine')))
  tabs.adopt(terminal, liveSession('a', { opener: 'agent', label: 'web-1' }))
  tabs.adopt(terminal, liveSession('b', { opener: 'agent', label: 'db-1' }))
  await flushPromises()
  const marked = () => wrapper.findAll('.tab').map((tab) => tab.find('.approval-mark').exists())
  return { wrapper, approvals, terminal, tabs, marked }
}

test('every tab with a request is marked and counted, until it is settled', async () => {
  const { wrapper, approvals, terminal, marked } = await mountWindow()
  const button = wrapper.get('[name=toggle-approvals]')
  expect(marked()).toEqual([false, true, false])
  expect(button.text()).toBe('Approvals: 1 waiting')
  approvals.ask(approvalRequest('pwd', { sessionId: 'b' }))
  await flushPromises()
  expect(marked()).toEqual([false, true, true])
  expect(button.text()).toBe('Approvals: 2 waiting')
  approvals.drop('request-ls')
  terminal.end('exited', 'b')
  await flushPromises()
  expect(marked()).toEqual([false, false, false])
  expect(button.text()).toBe('Approvals')
})

test('the list leads to the tab and answers nothing', async () => {
  const { wrapper, approvals, tabs } = await mountWindow()
  approvals.ask(approvalRequest('pwd', { sessionId: 'b' }))
  await wrapper.get('[name=toggle-approvals]').trigger('click')
  const shown = wrapper.findAll('[name=show-approval]')
  expect(shown.map((entry) => entry.text())).toEqual(['Show web-1', 'Show db-1'])
  await shown[1]?.trigger('click')
  expect(tabs.activeTab?.label).toBe('db-1')
  expect(approvals.answers).toEqual([])
})

test('a new request takes the focus from nothing', async () => {
  const { approvals, tabs } = await mountWindow()
  const field = document.body.appendChild(document.createElement('input'))
  field.focus()
  const active = tabs.activeTabId
  approvals.ask(approvalRequest('pwd', { sessionId: 'b' }))
  await flushPromises()
  expect(document.activeElement).toBe(field)
  expect(tabs.activeTabId).toBe(active)
  field.remove()
})

test('the time to answer is chosen here, and a change that fails is taken back', async () => {
  const { wrapper, approvals } = await mountWindow()
  approvals.timeout = { minutes: 7, min: 1, max: 30 }
  await wrapper.get('[name=toggle-approvals]').trigger('click')
  await flushPromises()
  const choice = wrapper.get<HTMLSelectElement>('[name=approval-timeout]')
  const offered = wrapper.findAll('option').map((option) => option.element.value)
  expect(offered).toEqual(['1', '2', '5', '7', '10', '15', '30'])
  expect(choice.element.value).toBe('7')
  await choice.setValue('10')
  await flushPromises()
  expect(approvals.timeout.minutes).toBe(10)
  approvals.error = new Error('x', { cause: { code: 'approval.timeout_storage', detail: 'full' } })
  await choice.setValue('1')
  await flushPromises()
  expect(choice.element.value).toBe('10')
  expect(wrapper.get('.failure').text()).toContain('could not be read or saved: full')
})

test('a window without the service shows nothing', () => {
  const wrapper = mount(ApprovalSection, { global: { plugins: [createTranslations()] } })
  expect(wrapper.find('button').exists()).toBe(false)
})
