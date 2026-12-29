import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { ownTheme } from '../../../services/themes/__tests__/ownThemeFixture'
import { useThemeName } from '../useThemeName'

test('translates the names that come with Pegasus and keeps those of the user', () => {
  const NameSample = defineComponent(() => {
    const nameOf = useThemeName()
    return () => `${nameOf(ownTheme({ id: 'nord', name: '' }))}, ${nameOf(ownTheme())}`
  })
  const wrapper = mount(NameSample, { global: { plugins: [createTranslations()] } })
  expect(wrapper.text()).toBe('Nord, Mine')
})
