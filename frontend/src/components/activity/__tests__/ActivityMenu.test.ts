import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import ActivityMenu from '../ActivityMenu.vue'
import { mountActivity } from './mountActivity'

enableAutoUnmount(afterEach)

test('every tab with a request is marked and counted, until it is settled', async () => {
  const { wrapper, approvals, terminal } = await mountActivity()
  const button = wrapper.get('[name=toggle-activity]')
  const marked = () => wrapper.findAll('.tab').map((tab) => tab.find('.approval-mark').exists())
  expect(marked()).toEqual([false, true, false])
  expect(button.attributes('aria-label')).toBe('Activity, 1 approval waiting')
  approvals.ask(approvalRequest('pwd', { sessionId: 'b' }))
  await flushPromises()
  expect(marked()).toEqual([false, true, true])
  expect(button.get('.count').text()).toBe('2')
  approvals.drop('request-ls')
  terminal.end('exited', 'b')
  await flushPromises()
  expect(marked()).toEqual([false, false, false])
  expect(button.find('.count').exists()).toBe(false)
})

test('offers each connected server once', async () => {
  const { wrapper, terminal, click } = await mountActivity()
  await click('[name=toggle-activity]')
  const names = () => wrapper.findAll('[role=menuitem]').map((item) => item.attributes('name'))
  expect(names()).toEqual([
    'open-approvals',
    'open-agentchanges',
    'open-audit',
    'monitor-root@10.0.0.1:22',
    'monitor-root@10.0.0.2:22',
  ])
  for (const id of ['mine', 'a', 'b']) terminal.end('exited', id)
  await flushPromises()
  expect(names()).toEqual(['open-approvals', 'open-agentchanges', 'open-audit'])
  expect(wrapper.text()).toContain('Connect to a server first.')
})

test('an item opens a tab, over the terminal that stays active', async () => {
  const { wrapper, tabs, open } = await mountActivity()
  const active = tabs.activeTabId
  await open('open-audit')
  expect(wrapper.find('[role=menu]').exists()).toBe(false)
  const selected = wrapper.findAll('[role=tab][aria-selected=true]')
  expect(selected.map((tab) => tab.text())).toEqual([expect.stringContaining('Audit log')])
  expect(tabs.activeTabId).toBe(active)
})

test('a window without the services shows nothing', () => {
  const plugins = [createPinia(), createTranslations()]
  expect(mount(ActivityMenu, { global: { plugins } }).find('button').exists()).toBe(false)
})

test('the agent changes open in a tab', async () => {
  const { wrapper, open } = await mountActivity()
  await open('open-agentchanges')
  expect(wrapper.get('[role=tab][aria-selected=true]').text()).toContain('Agent changes')
  expect(wrapper.get('article h2').text()).toBe('/etc/nginx/nginx.conf')
})
