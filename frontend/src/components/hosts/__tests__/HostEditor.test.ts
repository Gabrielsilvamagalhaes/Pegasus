import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { defineComponent, h, type PropType } from 'vue'
import { useHostFormSection } from '../../../composables/hosts/useHostForm'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import type { Host } from '../../../types/hosts/host'
import HostEditor from '../HostEditor.vue'

test('sections receive the host, and form sections hear about the save', async () => {
  const [host] = savedHosts()
  const heard: string[] = []
  const formSection = defineComponent(() => {
    useHostFormSection().onSaved(async (saved) => {
      heard.push(saved.name)
    })
    return () => h('fieldset', 'form section')
  })
  const settingsSection = defineComponent({
    props: { host: { type: Object as PropType<Host>, required: true } },
    setup: (props) => () => h('section', `settings of ${props.host.name}`),
  })
  const wrapper = mount(HostEditor, {
    props: { host: host ?? null, formSections: [formSection], settingsSections: [settingsSection] },
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: { [hostServiceKey as symbol]: new FakeHostService(savedHosts()) },
    },
  })
  expect(wrapper.get('form').text()).toContain('form section')
  expect(wrapper.get('section').text()).toBe('settings of db-1')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(heard).toEqual(['db-1'])
  expect(wrapper.emitted('close')).toHaveLength(1)
})
