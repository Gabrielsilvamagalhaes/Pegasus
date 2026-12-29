import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeChatWidthStorage } from '../../../services/window/__tests__/FakeChatWidthStorage'
import { chatWidthStorageKey } from '../../../services/window/chatWidthStorage'
import { chatWidths, useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import ChatFrame from '../ChatFrame.vue'
import ChatToggle from '../ChatToggle.vue'

beforeEach(() => setActivePinia(createPinia()))

function mountFrame(storage = new FakeChatWidthStorage()) {
  const wrapper = mount(ChatFrame, {
    slots: { default: 'hello' },
    global: {
      plugins: [createTranslations()],
      provide: { [chatWidthStorageKey as symbol]: storage },
    },
  })
  const handle = wrapper.get('[role=separator]')
  const width = () => handle.attributes('aria-valuenow')
  return { wrapper, handle, storage, width }
}

test('dragging the edge to the left makes the chat wider, and that is remembered', async () => {
  const { handle, storage, width } = mountFrame()
  await handle.trigger('pointerdown', { button: 0, clientX: 700, pointerId: 1 })
  await handle.trigger('pointermove', { clientX: 600 })
  expect([width(), storage.saved]).toEqual([String(chatWidths.usual + 100), null])
  await handle.trigger('pointerup')
  expect(storage.saved).toBe(chatWidths.usual + 100)
  await handle.trigger('pointermove', { clientX: 500 })
  expect(width()).toBe(String(chatWidths.usual + 100))
})

test('dragging the edge marks no text in the window', () => {
  const press = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
  mountFrame().handle.element.dispatchEvent(press)
  expect(press.defaultPrevented).toBe(true)
})

test('the chat gets neither too narrow nor too wide', async () => {
  const { handle, width } = mountFrame()
  await handle.trigger('pointerdown', { button: 0, clientX: 700, pointerId: 1 })
  await handle.trigger('pointermove', { clientX: 5000 })
  expect(width()).toBe(String(chatWidths.narrowest))
  await handle.trigger('pointermove', { clientX: -5000 })
  expect(width()).toBe(String(chatWidths.widest))
})

test('the arrows move the edge, and a double click puts it back', async () => {
  const { handle, storage, width } = mountFrame()
  await handle.trigger('keydown', { key: 'ArrowLeft' })
  expect(Number(width())).toBeGreaterThan(chatWidths.usual)
  await handle.trigger('keydown', { key: 'Enter' })
  await handle.trigger('dblclick')
  expect([width(), storage.saved]).toEqual([String(chatWidths.usual), chatWidths.usual])
})

test('starts as wide as it was left', () => {
  const storage = new FakeChatWidthStorage()
  storage.saved = 500
  expect(mountFrame(storage).width()).toBe('500')
})

test('the button of the header opens the chat and closes it', async () => {
  const button = mount(ChatToggle, { global: { plugins: [createTranslations()] } }).get('button')
  await button.trigger('click')
  expect([useChatPanelStore().isOpen, button.attributes('aria-expanded')]).toEqual([true, 'true'])
  await button.trigger('click')
  expect(useChatPanelStore().isOpen).toBe(false)
})

test('the button of the header takes the focus when the chat closes', async () => {
  const wrapper = mount(ChatToggle, {
    attachTo: document.body,
    global: { plugins: [createTranslations()] },
  })
  const chat = useChatPanelStore()
  chat.show()
  await flushPromises()
  expect(document.activeElement).toBe(document.body)
  chat.isOpen = false
  await flushPromises()
  expect(document.activeElement).toBe(wrapper.get('button').element)
  wrapper.unmount()
})
