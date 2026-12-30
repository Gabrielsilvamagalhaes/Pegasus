import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { mountActivity } from '../../../components/activity/__tests__/mountActivity'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'

enableAutoUnmount(afterEach)

test('the list leads to the tab and answers nothing', async () => {
  const { wrapper, approvals, tabs, open } = await mountActivity()
  approvals.ask(approvalRequest('pwd', { sessionId: 'b' }))
  await open('open-approvals')
  const requests = wrapper.findAll('[data-request]')
  expect(requests.map((request) => request.get('pre').text())).toEqual(['ls', 'pwd'])
  expect(requests.map((request) => request.findAll('button').length)).toEqual([1, 1])
  await requests[1]?.get('[name=show-approval]').trigger('click')
  expect(tabs.activeTab?.label).toBe('db-1')
  expect(tabs.activeViewId).toBeNull()
  expect(approvals.answers).toEqual([])
})

test('a request that is settled leaves the list', async () => {
  const { wrapper, approvals, open } = await mountActivity()
  await open('open-approvals')
  approvals.drop('request-ls')
  await flushPromises()
  expect(wrapper.find('[data-request]').exists()).toBe(false)
  expect(wrapper.text()).toContain('The agent is not waiting for you.')
})

test('a new request takes the focus from nothing', async () => {
  const { approvals, tabs } = await mountActivity()
  const field = document.body.appendChild(document.createElement('input'))
  field.focus()
  const active = tabs.activeTabId
  approvals.ask(approvalRequest('pwd', { sessionId: 'b' }))
  await flushPromises()
  expect(document.activeElement).toBe(field)
  expect([tabs.activeTabId, tabs.activeViewId]).toEqual([active, null])
  field.remove()
})

test('the time to answer is chosen here, and a change that fails is taken back', async () => {
  const { wrapper, approvals, open } = await mountActivity()
  approvals.timeout = { minutes: 7, min: 1, max: 30 }
  await open('open-approvals')
  const choice = wrapper.get<HTMLSelectElement>('[name=approval-timeout]')
  const offered = choice.findAll('option').map((option) => option.element.value)
  expect(offered).toEqual(['1', '2', '5', '7', '10', '15', '30', '0'])
  expect(choice.element.value).toBe('7')
  await choice.setValue('10')
  await flushPromises()
  expect(approvals.timeout.minutes).toBe(10)
  expect(choice.findAll('option').at(-1)?.text()).toBe('Never')
  await choice.setValue('0')
  await flushPromises()
  expect(approvals.timeout.minutes).toBe(0)
  expect(choice.element.value).toBe('0')
  await choice.setValue('10')
  await flushPromises()
  approvals.error = new Error('x', { cause: { code: 'approval.timeout_storage', detail: 'full' } })
  await choice.setValue('1')
  await flushPromises()
  expect(choice.element.value).toBe('10')
  expect(wrapper.get('.failure').text()).toContain('could not be read or saved: full')
})
