import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeFileIconSet,
  FakeFileIconStorage,
} from '../../../services/files/__tests__/FakeFileIcons'
import { fileIconSetKey } from '../../../services/files/icons/fileIconSet'
import { fileIconStorageKey } from '../../../services/files/icons/fileIconStorage'
import { FakeFontStorage } from '../../../services/fonts/__tests__/FakeFontStorage'
import { fontStorageKey } from '../../../services/fonts/fontStorage'
import { FakeGlassLookStorage } from '../../../services/glass/__tests__/FakeGlassLookStorage'
import { defaultGlassLook, glassLookStorageKey } from '../../../services/glass/glassLookStorage'
import { FakeOpeningStorage } from '../../../services/opening/__tests__/FakeOpening'
import { openingStorageKey } from '../../../services/opening/openingStorage'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { themeStorageKey } from '../../../services/themes/themeStorage'
import { useGlassLookStore } from '../../../stores/glass/useGlassLookStore'
import { useThemeStore } from '../../../stores/themes/useThemeStore'
import AppearanceSettings from '../AppearanceSettings.vue'

beforeEach(() => setActivePinia(createPinia()))
enableAutoUnmount(afterEach)

async function mountAppearance() {
  const themes = new FakeThemeStorage()
  const fileIcons = new FakeFileIconStorage()
  const glassLook = new FakeGlassLookStorage()
  const opening = new FakeOpeningStorage()
  const provide = {
    [openingStorageKey as symbol]: opening,
    [glassLookStorageKey as symbol]: glassLook,
    [fontStorageKey as symbol]: new FakeFontStorage(),
    [themeStorageKey as symbol]: themes,
    [fileIconStorageKey as symbol]: fileIcons,
    [fileIconSetKey as symbol]: new FakeFileIconSet().load,
  }
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(AppearanceSettings, { attachTo: document.body, global })
  await flushPromises()
  const click = async (name: string) => {
    const button = wrapper.get(`[name=${name}]`)
    await button.trigger(button.attributes('type') === 'submit' ? 'submit' : 'click')
    await flushPromises()
  }
  const type = (name: string, text: string) => wrapper.get(`[name=${name}]`).setValue(text)
  const typedIn = (name: string) => wrapper.get<HTMLInputElement>(`[name=${name}]`).element.value
  return { themes, opening, fileIcons, glassLook, wrapper, click, type, typedIn }
}

test('the clicked theme and file icons count at once', async () => {
  const { themes, fileIcons, wrapper, click } = await mountAppearance()
  expect(wrapper.findAll('[name^=theme-]')).toHaveLength(9)
  await click('theme-dracula')
  expect(themes.saved.chosen).toBe('dracula')
  expect(wrapper.get('[name=theme-dracula]').attributes('aria-pressed')).toBe('true')
  expect(wrapper.text()).toContain('Customize makes a copy of Dracula')
  expect(wrapper.findAll('[name=file-icons-material] img')).toHaveLength(8)
  await click('file-icons-simple')
  expect(fileIcons.saved).toBe('simple')
})

test('only liquid glass is marked as experimental, and so is a copy of it', async () => {
  const { wrapper, click, type } = await mountAppearance()
  const marked = () =>
    wrapper
      .findAll('[name^=theme-]')
      .filter((card) => card.text().includes('Experimental'))
      .map((card) => card.attributes('name'))
  expect(marked()).toEqual(['theme-liquid-glass'])
  await click('theme-liquid-glass')
  await click('edit-theme')
  await type('theme-name', 'Mine')
  await click('save-theme')
  expect(wrapper.get('h2 .badge').text()).toBe('Experimental')
})

test('liquid glass is one card, in dark or light', async () => {
  const { themes, wrapper, click } = await mountAppearance()
  expect(wrapper.find('[name=glass-light]').exists()).toBe(false)
  await click('theme-liquid-glass')
  expect(wrapper.get('[name=glass-dark]').attributes('aria-pressed')).toBe('true')
  await click('glass-light')
  expect(themes.saved.chosen).toBe('liquid-glass-light')
  expect(wrapper.findAll('[name^=theme-]')).toHaveLength(9)
  expect(wrapper.get('[name=theme-liquid-glass-light]').attributes('aria-pressed')).toBe('true')
})

test('a copy of liquid glass stays of glass', async () => {
  const { themes, wrapper, click } = await mountAppearance()
  await click('theme-liquid-glass')
  await click('edit-theme')
  await click('save-theme')
  expect(themes.saved.own).toMatchObject([{ name: 'My Liquid Glass', material: 'glass' }])
  expect(wrapper.find('[name=glass-light]').exists()).toBe(false)
})

test('the look of the glass is chosen where a theme of glass is', async () => {
  const { glassLook, wrapper, click, type } = await mountAppearance()
  expect(wrapper.find('[name=glass-tint]').exists()).toBe(false)
  await click('theme-liquid-glass')
  expect(wrapper.get('[name=reset-glass]').attributes('disabled')).toBeDefined()
  await click('wallpaper-aurora')
  await click('glass-motion-calm')
  await type('glass-tint', '80')
  await type('glass-bend', '10')
  await wrapper.get('[name=glass-drifts]').setValue(false)
  expect(glassLook.saved).toEqual({
    tint: 80,
    bend: 10,
    motion: 'calm',
    wallpaper: 'aurora',
    drifts: false,
  })
  expect(wrapper.get('[name=wallpaper-aurora]').attributes('aria-pressed')).toBe('true')
  await click('reset-glass')
  expect(glassLook.saved).toEqual(defaultGlassLook)
})

test('says when the computer draws less of the glass', async () => {
  const { wrapper, click } = await mountAppearance()
  await click('theme-liquid-glass')
  useGlassLookStore().effort = 'none'
  await flushPromises()
  expect(wrapper.get('[role=status]').text()).toContain('simpler glass')
})

test('customizes a copy, and keeps it on Save', async () => {
  const { themes, wrapper, click, type, typedIn } = await mountAppearance()
  await click('theme-nord')
  await click('edit-theme')
  expect(document.activeElement?.getAttribute('name')).toBe('theme-name')
  expect(typedIn('theme-name')).toBe('My Nord')
  expect(wrapper.find('[name=delete-theme]').exists()).toBe(false)
  await type('theme-name', 'Fjord')
  await type('code-surface', '#101010')
  await type('color-brightRed', '#ff0000')
  expect(useThemeStore().shown.window.surface).toBe('#101010')
  await click('save-theme')
  expect(themes.saved.own).toMatchObject([
    { name: 'Fjord', window: { surface: '#101010' }, terminal: { brightRed: '#ff0000' } },
  ])
  expect(wrapper.text()).toContain('You made this theme.')
  expect(wrapper.get(`[name=theme-${themes.saved.chosen}]`).text()).toContain('Yours')
})

test('cancel leaves everything as it was', async () => {
  const { themes, click, type } = await mountAppearance()
  await click('edit-theme')
  await type('code-text', '#ffffff')
  await click('cancel-theme')
  expect(themes.saved.own).toEqual([])
  expect(useThemeStore().shown.id).toBe('pegasus')
  expect(document.activeElement?.getAttribute('name')).toBe('edit-theme')
})

test('a theme without a name gets one', async () => {
  const { themes, click, type } = await mountAppearance()
  await click('edit-theme')
  await type('theme-name', '  ')
  await click('save-theme')
  expect(themes.saved.own[0]?.name).toBe('My theme')
})

test('says when a color is hard to read, and fixes it', async () => {
  const { wrapper, click, type, typedIn } = await mountAppearance()
  await click('edit-theme')
  expect(wrapper.find('[role=status]').exists()).toBe(false)
  await type('code-you', '#30406a')
  expect(wrapper.get('[role=status]').text()).toMatch(/Hard to read: 1\.\d to 1, needs 4\.5/)
  await click('fix-you')
  expect(wrapper.find('[role=status]').exists()).toBe(false)
  expect(typedIn('code-you')).not.toBe('#30406a')
})

test('a code that is no color changes nothing and does not stay', async () => {
  const { wrapper, click, type, typedIn } = await mountAppearance()
  await click('edit-theme')
  await type('code-agent', '#12')
  expect(useThemeStore().shown.window.agent).toBe('#f2b552')
  expect(typedIn('code-agent')).toBe('#12')
  await wrapper.get('[name=code-agent]').trigger('blur')
  expect(typedIn('code-agent')).toBe('#f2b552')
})

test('deletes a theme of the user after asking', async () => {
  const { themes, wrapper, click } = await mountAppearance()
  await click('edit-theme')
  await click('save-theme')
  await click('edit-theme')
  await click('delete-theme')
  expect(wrapper.get('dialog').text()).toContain('Delete My Pegasus?')
  await click('keep-theme')
  expect(themes.saved.own).toHaveLength(1)
  await click('delete-theme')
  await click('confirm-delete-theme')
  expect(themes.saved).toEqual({ chosen: 'pegasus', own: [] })
  expect(wrapper.find('[name=edit-theme]').exists()).toBe(true)
})

test('the opening animation can be turned off and on', async () => {
  const { opening, wrapper } = await mountAppearance()
  const box = wrapper.get<HTMLInputElement>('[name=opening-animation]')
  expect(box.element.checked).toBe(true)
  await box.setValue(false)
  expect(opening.isOn).toBe(false)
  expect(box.element.checked).toBe(false)
  await box.setValue(true)
  expect(opening.isOn).toBe(true)
})
