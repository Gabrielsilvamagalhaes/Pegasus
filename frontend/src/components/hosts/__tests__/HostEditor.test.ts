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
import { hostFormSections } from '../hostFormSections'
import { hostSettingsSections } from '../hostSettingsSections'
import { hostSectionFakes } from './hostSectionFakes'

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

/** Mounts the form with the sections of the application and only the shared fakes. */
async function mountRealSections(host: Host | null) {
  const provide = {
    ...hostSectionFakes(),
    [hostServiceKey as symbol]: new FakeHostService(savedHosts()),
  }
  const global = { plugins: [createPinia(), createTranslations()], provide }
  const wrapper = mount(HostEditor, { props: { host }, global })
  await flushPromises()
  return wrapper
}

// A section that needs a service either throws without it or shows nothing.
test.each([
  ['a new host', null, hostFormSections],
  ['a saved host', savedHosts()[0] ?? null, [...hostFormSections, ...hostSettingsSections]],
])('hostSectionFakes has the services of every section of %s', async (_, host, sections) => {
  const wrapper = await mountRealSections(host)
  const empty = sections.filter((section) => !wrapper.findComponent(section).text())
  // The file name the compiler gives a component, which its public type leaves out.
  const names = empty.map((section) => String(Reflect.get(section, '__name')))
  expect(names, 'sections without a line in hostSectionFakes.ts').toEqual([])
})

test('a key path that cannot be used saves no host and says why', async () => {
  const hosts = new FakeHostService(savedHosts())
  const provide = { ...hostSectionFakes(), [hostServiceKey as symbol]: hosts }
  const global = { plugins: [createPinia(), createTranslations()], provide }
  const wrapper = mount(HostEditor, { props: { host: null }, global })
  await wrapper.get('input[value="key"]').setValue()
  await wrapper.get('input[name="key-path"]').setValue('id_ed25519')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(wrapper.text()).toContain('The key path id_ed25519 is relative.')
  expect(wrapper.emitted('close')).toBeUndefined()
  expect(await hosts.list()).toHaveLength(savedHosts().length)
})
