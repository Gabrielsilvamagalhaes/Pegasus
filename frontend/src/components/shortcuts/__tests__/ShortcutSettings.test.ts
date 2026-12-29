import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeShortcutStorage } from '../../../services/shortcuts/__tests__/FakeShortcutStorage'
import { shortcutStorageKey } from '../../../services/shortcuts/shortcutStorage'
import { useShortcutStore } from '../../../stores/shortcuts/useShortcutStore'
import type { ShortcutAction } from '../../../types/shortcuts/shortcut'
import ShortcutSettings from '../ShortcutSettings.vue'

beforeEach(() => setActivePinia(createPinia()))
enableAutoUnmount(afterEach)

const ctrlShift = { ctrlKey: true, shiftKey: true }

function mountShortcuts() {
  const storage = new FakeShortcutStorage()
  const wrapper = mount(ShortcutSettings, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: { [shortcutStorageKey as symbol]: storage },
    },
  })
  const row = (action: ShortcutAction) => wrapper.get(`[data-action=${action}]`)
  const keysOf = (action: ShortcutAction) =>
    row(action)
      .findAll('[name=change-shortcut]')
      .map((key) => key.text())
  const box = () => wrapper.get('[name=record-keys]')
  const press = (key: string, held = {}) => box().trigger('keydown', { key, ...held })
  const click = (name: string) => wrapper.get(`[name=${name}]`).trigger('click')
  return { storage, wrapper, row, keysOf, box, press, click }
}

test('records new keys, saves them and says what they are now', async () => {
  const { storage, wrapper, row, keysOf, box, press, click } = mountShortcuts()
  await row('sidebar').get('[name=change-shortcut]').trigger('click')
  expect(document.activeElement).toBe(box().element)
  expect(useShortcutStore().isRecording).toBe(true)
  await press('Y', ctrlShift)
  expect(wrapper.get('dialog [role=status]').text()).toBe('These keys are free.')
  await click('save-shortcut')
  expect(wrapper.find('dialog').exists()).toBe(false)
  expect([keysOf('sidebar')[0], useShortcutStore().isRecording]).toEqual(['Ctrl+Shift+Y', false])
  expect(storage.saved.sidebar?.[0]).toBe('Ctrl+Shift+Y')
  await row('sidebar').get('[name=restore-shortcut]').trigger('click')
  expect(storage.saved).toEqual({})
})

test('names the action that loses its keys before it does', async () => {
  const { wrapper, row, keysOf, press } = mountShortcuts()
  await row('chat').get('[name=add-shortcut]').trigger('click')
  await press('P', ctrlShift)
  expect(wrapper.get('dialog [role=status]').text()).toBe(
    'Now used by "Search hosts, tabs and actions", which will be left without a shortcut.',
  )
  expect(wrapper.get('[name=save-shortcut]').text()).toBe('Use it here')
  await press('Enter')
  expect(keysOf('search')).toEqual([])
  expect(keysOf('chat')).toContain('Ctrl+Shift+P')
})

test('Enter does not save keys that are refused, and Esc leaves all as it was', async () => {
  const { storage, wrapper, row, press } = mountShortcuts()
  await row('chat').get('[name=add-shortcut]').trigger('click')
  await press('c', { ctrlKey: true })
  await press('Enter')
  expect(wrapper.get('[name=save-shortcut]').attributes('disabled')).toBeDefined()
  expect(wrapper.find('[name=remove-shortcut]').exists()).toBe(false)
  await press('Escape')
  expect(wrapper.find('dialog').exists()).toBe(false)
  expect(storage.saved).toEqual({})
})

test('removes a shortcut and restores them all', async () => {
  const { row, keysOf, click } = mountShortcuts()
  const before = keysOf('search')
  await row('search').get('[name=change-shortcut]').trigger('click')
  await click('remove-shortcut')
  expect(keysOf('search')).toHaveLength(before.length - 1)
  await click('restore-all-shortcuts')
  expect(keysOf('search')).toEqual(before)
})

test('finds a shortcut by its name or its keys', async () => {
  const { wrapper } = mountShortcuts()
  const names = () => wrapper.findAll('li .name').map((name) => name.text())
  await wrapper.get('[name=find-shortcut]').setValue('docker')
  expect(names()).toEqual(['Show or hide Docker'])
  await wrapper.get('[name=find-shortcut]').setValue('ctrl+shift+p')
  expect(names()).toEqual(['Search hosts, tabs and actions'])
  await wrapper.get('[name=find-shortcut]').setValue('nothing like it')
  expect(wrapper.get('[role=status]').text()).toBe('No shortcut has this name or these keys.')
})
