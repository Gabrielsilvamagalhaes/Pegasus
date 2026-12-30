import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeFontStorage } from '../../../services/fonts/__tests__/FakeFontStorage'
import { fontStorageKey } from '../../../services/fonts/fontStorage'
import FontChoice from '../FontChoice.vue'

beforeEach(() => setActivePinia(createPinia()))

test('the clicked font and the whole window count at once', async () => {
  const fonts = new FakeFontStorage()
  const provide = { [fontStorageKey as symbol]: fonts }
  const wrapper = mount(FontChoice, { global: { plugins: [createTranslations()], provide } })
  const pressed = () => wrapper.findAll('[aria-pressed=true]').map((button) => button.text())
  expect(wrapper.findAll('[name^="font-"][type=button]')).toHaveLength(5)
  expect(pressed()).toEqual(['JetBrains Mono'])

  await wrapper.get('[name="font-IBM Plex Mono"]').trigger('click')
  await wrapper.get('[name=font-whole-window]').setValue(true)
  expect(pressed()).toEqual(['IBM Plex Mono'])
  expect(fonts.saved).toEqual({ family: 'IBM Plex Mono', isInWholeWindow: true })
})
