import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { serverAlert } from '../../../services/serveralert/__tests__/FakeServerAlertService'
import { mountActivity } from '../../activity/__tests__/mountActivity'

enableAutoUnmount(afterEach)

const toast = () => document.querySelector('.alert-toast')

async function press(name: string): Promise<void> {
  document.querySelector<HTMLElement>(`[name=${name}]`)?.click()
  await flushPromises()
}

test('tells of new alerts one after the other, and not of old ones', async () => {
  const { serverAlerts } = await mountActivity()
  serverAlerts.become([serverAlert({ mountedOn: '/old' })])
  await flushPromises()
  expect(toast()).toBeNull()
  serverAlerts.raise([serverAlert(), serverAlert({ metric: 'cpu', mountedOn: '', percent: 96 })])
  await flushPromises()
  expect(toast()?.textContent).toContain('db-1: /srv is 93% full')
  await press('dismiss-alert')
  expect(toast()?.textContent).toContain('db-1: CPU at 96%')
  await press('dismiss-alert')
  expect(toast()).toBeNull()
})

test('leads to the monitoring, and says nothing over it', async () => {
  const { serverAlerts, tabs } = await mountActivity()
  serverAlerts.raise([serverAlert()])
  await flushPromises()
  await press('show-alert')
  expect(tabs.activeViewId).toBe('monitoring root@10.0.0.2:22')
  expect(toast()).toBeNull()
  serverAlerts.raise([serverAlert({ mountedOn: '/data' })])
  await flushPromises()
  expect(toast()).toBeNull()
})

test('goes when the alert is over, also if it comes back untold', async () => {
  const { serverAlerts } = await mountActivity()
  serverAlerts.raise([serverAlert()])
  await flushPromises()
  serverAlerts.become([])
  await flushPromises()
  expect(toast()).toBeNull()
  serverAlerts.become([serverAlert()])
  await flushPromises()
  expect(toast()).toBeNull()
})
