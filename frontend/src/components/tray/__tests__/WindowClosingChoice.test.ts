import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeTrayService } from '../../../services/tray/__tests__/FakeTrayService'
import WindowClosingChoice from '../WindowClosingChoice.vue'

async function mountChoice(service: FakeTrayService) {
  const wrapper = mount(WindowClosingChoice, {
    props: { service },
    global: { plugins: [createTranslations()] },
  })
  await flushPromises()
  return { wrapper, box: wrapper.get<HTMLInputElement>('[name=keep-running]') }
}

test('is on until the user turns it off', async () => {
  const service = new FakeTrayService()
  const { wrapper, box } = await mountChoice(service)
  expect(box.element.checked).toBe(true)
  expect(wrapper.text()).toContain('choose Quit Pegasus in the menu of the icon')
  await box.setValue(false)
  await flushPromises()
  expect([box.element.checked, service.current.keepsRunning]).toEqual([false, false])
})

test('says why a change was not saved', async () => {
  const service = new FakeTrayService()
  const cause = { code: 'tray.not_saved', detail: 'disk full' }
  service.error = new Error('rejected', { cause })
  const { wrapper, box } = await mountChoice(service)
  await box.setValue(false)
  await flushPromises()
  expect(box.element.checked).toBe(true)
  expect(wrapper.get('[role=alert]').text()).toContain('could not be saved: disk full')
})

test('cannot be chosen on a desktop without a tray', async () => {
  const service = new FakeTrayService()
  service.current = { isAvailable: false, keepsRunning: true }
  const { wrapper, box } = await mountChoice(service)
  expect([box.element.disabled, box.element.checked]).toEqual([true, false])
  expect(wrapper.text()).toContain('This desktop has no system tray')
})
