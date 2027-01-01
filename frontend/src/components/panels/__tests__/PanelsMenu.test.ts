import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeDockerService } from '../../../services/docker/__tests__/FakeDockerService'
import { dockerServiceKey } from '../../../services/docker/dockerService'
import { FakeSystemdService } from '../../../services/systemd/__tests__/FakeSystemdService'
import { systemdServiceKey } from '../../../services/systemd/systemdService'
import { useSystemdPanelStore } from '../../../stores/systemd/useSystemdPanelStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { useSidePanelStore } from '../../../stores/window/useSidePanelStore'
import PanelsMenu from '../PanelsMenu.vue'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const everyService = () => ({
  [dockerServiceKey as symbol]: new FakeDockerService(),
  [systemdServiceKey as symbol]: new FakeSystemdService(),
})

function mountMenu(provide: Record<symbol, unknown> = everyService()) {
  const wrapper = mount(PanelsMenu, {
    attachTo: document.body,
    global: { plugins: [createTranslations()], provide },
  })
  const button = wrapper.get('[name=open-panels]')
  const pick = async (name: string) => {
    await button.trigger('click')
    await wrapper.get(`[name=toggle-${name}]`).trigger('click')
    await flushPromises()
  }
  return { wrapper, button, pick }
}

test('lists the panels, with a mark on the open one', async () => {
  const { wrapper, button } = mountMenu()
  useSystemdPanelStore().toggle()
  await button.trigger('click')
  const rows = wrapper.findAll('[role=menuitemcheckbox]')
  expect(rows.map((row) => [row.get('strong').text(), row.attributes('aria-checked')])).toEqual([
    ['Chat', 'false'],
    ['Docker', 'false'],
    ['Services', 'true'],
  ])
  expect(document.activeElement).toBe(rows[0]?.element)
  await rows[0]?.trigger('keydown', { key: 'ArrowDown' })
  expect(document.activeElement).toBe(rows[1]?.element)
})

test('opens one panel in place of the other, and closes the one picked again', async () => {
  const { button, pick } = mountMenu()
  const place = useSidePanelStore()
  await pick('chat')
  expect([place.shown, useChatPanelStore().isFieldWanted]).toEqual(['chat', true])
  expect(button.classes()).toContain('shown')
  await pick('docker')
  expect(place.shown).toBe('docker')
  await pick('services')
  expect(place.shown).toBe('services')
  await pick('services')
  expect(place.shown).toBeNull()
  expect(button.classes()).not.toContain('shown')
})

test('offers no panel without its service', async () => {
  const { wrapper, button } = mountMenu({})
  await button.trigger('click')
  expect(wrapper.findAll('[role=menuitemcheckbox]')).toHaveLength(1)
})

test('the button takes the focus when the chat closes, and not from elsewhere', async () => {
  const { button } = mountMenu()
  const elsewhere = document.body.appendChild(document.createElement('button'))
  const chat = useChatPanelStore()
  chat.show()
  await flushPromises()
  elsewhere.focus()
  chat.isOpen = false
  await flushPromises()
  expect(document.activeElement).toBe(button.element)
  useSystemdPanelStore().toggle()
  await flushPromises()
  elsewhere.focus()
  useSystemdPanelStore().close()
  await flushPromises()
  expect(document.activeElement).toBe(elsewhere)
  elsewhere.remove()
})
