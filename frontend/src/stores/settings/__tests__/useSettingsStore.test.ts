import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useSettingsStore } from '../useSettingsStore'

beforeEach(() => setActivePinia(createPinia()))

test('opens a part, and later the same one', () => {
  const settings = useSettingsStore()
  settings.open()
  expect([settings.isOpen, settings.tab]).toEqual([true, 'agents'])
  settings.open('shortcuts')
  settings.close()
  expect(settings.isOpen).toBe(false)
  settings.open()
  expect([settings.isOpen, settings.tab]).toEqual([true, 'shortcuts'])
})
