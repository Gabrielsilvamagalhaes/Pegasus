import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { mountActivity } from '../../activity/__tests__/mountActivity'

enableAutoUnmount(afterEach)

const server = { user: 'root', address: '10.0.0.2', port: 22 }

/** The monitoring of db-1 with its limits open. */
async function openLimits() {
  const activity = await mountActivity()
  await activity.open('monitor-root@10.0.0.2:22')
  await activity.click('[name=alert-limits]')
  const set = async (name: string, value: string | boolean) => {
    await activity.wrapper.get(`[name=${name}]`).setValue(value)
    await flushPromises()
  }
  const isOpen = () => activity.wrapper.find('[role=dialog]').exists()
  return { ...activity, set, isOpen }
}

test('a limit counts on every server as soon as it is changed', async () => {
  const { wrapper, serverAlerts, set } = await openLimits()
  await set('limit-cpu', '85')
  await wrapper.get('[name=limit-cpu]').trigger('change')
  await set('alert-memory', false)
  expect(serverAlerts.shared.cpu).toEqual({ isOn: true, percent: 85 })
  expect(serverAlerts.shared.memory).toEqual({ isOn: false, percent: 90 })
  expect(wrapper.get('[name=limit-memory]').attributes('disabled')).toBeDefined()
  expect(wrapper.get('[aria-label=CPU]').text()).toContain('Alert above 85%')
})

test.each(['0', '', 'x', '9.'])('%j is no limit, and is not saved', async (typed) => {
  const { wrapper, serverAlerts, set } = await openLimits()
  await set('limit-storage', typed)
  await wrapper.get('[name=limit-storage]').trigger('change')
  expect(wrapper.get('[role=alert]').text()).toBe('Use a number from 1 to 99.')
  expect(serverAlerts.shared.storage.percent).toBe(90)
})

test('a server can have its own limits, and give them up', async () => {
  const { wrapper, serverAlerts, set } = await openLimits()
  await wrapper.get('[name=alert-scope][value=own]').trigger('change')
  await flushPromises()
  await set('limit-cpu', '70')
  await wrapper.get('[name=limit-cpu]').trigger('change')
  await flushPromises()
  expect((await serverAlerts.limitsOf(server)).cpu.percent).toBe(70)
  expect(serverAlerts.shared.cpu.percent).toBe(90)
  await wrapper.get('[name=alert-scope][value=shared]').trigger('change')
  await flushPromises()
  expect(wrapper.get<HTMLInputElement>('[name=limit-cpu]').element.value).toBe('90')
})

test('a change that is not saved says why, and what counts is back', async () => {
  const { wrapper, serverAlerts, set } = await openLimits()
  serverAlerts.error = new Error('disk full')
  await set('alert-cpu', false)
  expect(wrapper.get('[role=dialog] [role=alert]').text()).toContain('disk full')
  expect(wrapper.get<HTMLInputElement>('[name=alert-cpu]').element.checked).toBe(true)
})

test('Escape and a click elsewhere close the limits', async () => {
  const { wrapper, click, isOpen } = await openLimits()
  await wrapper.get('[role=dialog]').trigger('keydown', { key: 'Escape' })
  expect(isOpen()).toBe(false)
  expect(document.activeElement).toBe(wrapper.get('[name=alert-limits]').element)
  await click('[name=alert-limits]')
  await click('[role=dialog] h2')
  expect(isOpen()).toBe(true)
  await click('.view-layer h1')
  expect(isOpen()).toBe(false)
})
