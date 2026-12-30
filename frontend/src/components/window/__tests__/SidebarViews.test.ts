import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { useSidebarStore } from '../../../stores/window/useSidebarStore'
import SidebarViews from '../SidebarViews.vue'

beforeEach(() => setActivePinia(createPinia()))

test('shows the view that was picked, and says which one it is', async () => {
  const wrapper = mount(SidebarViews, { global: { plugins: [createTranslations()] } })
  const pressed = () => wrapper.findAll('button').map((view) => view.attributes('aria-pressed'))
  expect(pressed()).toEqual(['true', 'false', 'false'])
  await wrapper.get('[name=show-files]').trigger('click')
  expect([useSidebarStore().view, ...pressed()]).toEqual(['files', 'false', 'true', 'false'])
  await wrapper.get('[name=show-databases]').trigger('click')
  expect([useSidebarStore().view, ...pressed()]).toEqual(['databases', 'false', 'false', 'true'])
})
