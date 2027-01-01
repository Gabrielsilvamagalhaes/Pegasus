import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { mountActivity } from '../../../components/activity/__tests__/mountActivity'
import { chooseOption, offeredTexts } from '../../../components/dropdown/__tests__/dropdownInTests'
import {
  approvalRequest,
  queryRequest,
} from '../../../services/approval/__tests__/FakeApprovalService'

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

test('a query that no tab shows is answered here, and one with a tab there', async () => {
  const { wrapper, approvals, open } = await mountActivity()
  approvals.ask(queryRequest('SELECT 1', { sessionId: 'closed' }))
  approvals.ask(queryRequest('SELECT 2', { sessionId: 'b' }))
  await open('open-approvals')
  const requests = wrapper.findAll('[data-request]')
  expect(requests.map((request) => request.get('pre').text())).toEqual([
    'ls',
    'SELECT 2',
    'SELECT 1',
  ])
  expect(requests[1]?.find('[name=deny-request]').exists()).toBe(false)
  await requests[2]?.get('[name=denial-message]').setValue('not now')
  await requests[2]?.get('[name=deny-request]').trigger('click')
  await flushPromises()
  expect(approvals.answers).toEqual([
    { id: 'request-SELECT 1', choice: 'deny', message: 'not now' },
  ])
  expect(wrapper.findAll('[data-request]')).toHaveLength(2)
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
  const shown = () => wrapper.get('[name=approval-timeout]').text()
  expect(await offeredTexts(wrapper, 'approval-timeout')).toEqual([
    ...['1 minute', '2 minutes', '5 minutes', '7 minutes', '10 minutes', '15 minutes'],
    ...['30 minutes', 'Never'],
  ])
  expect(shown()).toBe('7 minutes')
  await chooseOption(wrapper, 'approval-timeout', '10 minutes')
  expect(approvals.timeout.minutes).toBe(10)
  await chooseOption(wrapper, 'approval-timeout', 'Never')
  expect(approvals.timeout.minutes).toBe(0)
  expect(shown()).toBe('Never')
  await chooseOption(wrapper, 'approval-timeout', '10 minutes')
  approvals.error = new Error('x', { cause: { code: 'approval.timeout_storage', detail: 'full' } })
  await chooseOption(wrapper, 'approval-timeout', '1 minute')
  expect(shown()).toBe('10 minutes')
  expect(wrapper.get('.failure').text()).toContain('could not be read or saved: full')
})
