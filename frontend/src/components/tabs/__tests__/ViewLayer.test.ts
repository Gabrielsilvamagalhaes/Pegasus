import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { mountActivity } from '../../activity/__tests__/mountActivity'

enableAutoUnmount(afterEach)

const audit = '[data-view-panel=audit]'

test('a view takes the focus and goes away with its tab', async () => {
  const { wrapper, tabs, click, open } = await mountActivity()
  await open('open-audit')
  expect(wrapper.get(audit).text()).toContain('web-1')
  expect(document.activeElement).toBe(wrapper.get('.view-layer').element)
  await click('[data-view=audit] [name=close-tab]')
  expect(wrapper.find(audit).exists()).toBe(false)
  expect(tabs.activeViewId).toBeNull()
})

test('a view behind another tab stays, and is not seen', async () => {
  const { wrapper, tabs, open } = await mountActivity()
  await open('open-audit')
  tabs.activate(tabs.tabs[0]?.tabId ?? '')
  await flushPromises()
  expect(wrapper.find(audit).exists()).toBe(true)
  expect(wrapper.get('.view-layer').attributes('style')).toContain('display: none')
})

test('a view under the host editor takes no input', async () => {
  const { wrapper, open } = await mountActivity()
  await open('open-audit')
  expect(wrapper.get('.view-layer').attributes('inert')).toBeUndefined()
  useHostStore().openEditor(null)
  await flushPromises()
  expect(wrapper.get('.view-layer').attributes('inert')).toBeDefined()
})

test('the system tray shows the requests that wait', async () => {
  const { wrapper, tray, tabs } = await mountActivity()
  tray.wantRequests()
  await flushPromises()
  expect(tabs.activeViewId).toBe('approvals')
  expect(wrapper.get('[data-view-panel=approvals]').text()).toContain('ls')
  wrapper.unmount()
  tabs.leaveView()
  tray.wantRequests()
  expect(tabs.activeViewId).toBeNull()
})
