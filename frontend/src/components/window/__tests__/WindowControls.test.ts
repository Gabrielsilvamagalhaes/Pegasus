import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeWindowFrame } from '../../../services/window/__tests__/FakeWindowFrame'
import { windowFrameKey } from '../../../services/window/windowFrame'
import WindowControls from '../WindowControls.vue'

afterEach(() => document.body.replaceChildren())

async function mountControls(frame: FakeWindowFrame | null) {
  const provide = frame ? { [windowFrameKey as symbol]: frame } : {}
  const wrapper = mount(WindowControls, {
    attachTo: document.body,
    global: { plugins: [createTranslations()], provide },
  })
  await flushPromises()
  return wrapper
}

const button = (name: string) =>
  document.querySelector<HTMLButtonElement>(`button[name="${name}-window"]`)

test('minimises, maximises and closes the window', async () => {
  const frame = new FakeWindowFrame()
  await mountControls(frame)
  button('minimise')?.click()
  button('close')?.click()
  expect(frame.asked).toEqual(['minimise', 'close'])
  button('maximise')?.click()
  await flushPromises()
  expect(frame.maximised).toBe(true)
  expect(button('maximise')?.title).toBe('Restore')
})

test('starts as the window is', async () => {
  const frame = new FakeWindowFrame()
  frame.maximised = true
  await mountControls(frame)
  expect(button('maximise')?.title).toBe('Restore')
})

// A dialog makes the header inert, and the system draws no other button to close with.
test('stays within reach under a modal dialog', async () => {
  await mountControls(new FakeWindowFrame())
  const dialog = document.body.appendChild(document.createElement('dialog'))
  dialog.showModal()
  await flushPromises()
  expect(dialog.contains(button('close'))).toBe(true)
  dialog.close()
  await flushPromises()
  expect(dialog.contains(button('close'))).toBe(false)
  expect(button('close')).not.toBeNull()
})

test('shows nothing without a window to control', async () => {
  await mountControls(null)
  expect(button('close')).toBeNull()
})
