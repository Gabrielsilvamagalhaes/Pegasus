import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { defineComponent, h, type PropType } from 'vue'
import { useHostFormSection } from '../../../composables/hosts/useHostForm'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import { FakeHostTrialService } from '../../../services/hosttrial/__tests__/FakeHostTrialService'
import { hostTrialServiceKey } from '../../../services/hosttrial/hostTrialService'
import type { Host } from '../../../types/hosts/host'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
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
      provide: {
        ...hostSectionFakes(),
        [hostServiceKey as symbol]: new FakeHostService(savedHosts()),
        [hostTrialServiceKey as symbol]: new FakeHostTrialService(),
      },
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

test('tests the connection as typed, before anything is saved', async () => {
  const hosts = new FakeHostService([])
  const trials = new FakeHostTrialService()
  const provide = {
    ...hostSectionFakes(),
    [hostServiceKey as symbol]: hosts,
    [hostTrialServiceKey as symbol]: trials,
  }
  const global = { plugins: [createPinia(), createTranslations()], provide }
  const wrapper = mount(HostEditor, { props: { host: null }, global })
  await wrapper.get('input[name="host-address"]').setValue('203.0.113.7')
  await wrapper.get('input[name="host-user"]').setValue('deploy')
  await wrapper.get('input[name="saved-password"]').setValue('typed')
  await wrapper.get('button[name="test-connection"]').trigger('click')
  await flushPromises()
  const authentication = passwordAuthentication
  expect(trials.tried).toEqual([
    {
      id: null,
      address: '203.0.113.7',
      port: 22,
      user: 'deploy',
      authentication,
      password: 'typed',
    },
  ])
  expect(wrapper.text()).toContain('The server accepted this login.')
  expect(await hosts.list()).toEqual([])
  // What was found out is not about what is typed now.
  await wrapper.get('input[name="host-user"]').setValue('root')
  expect(wrapper.text()).not.toContain('The server accepted this login.')
})
