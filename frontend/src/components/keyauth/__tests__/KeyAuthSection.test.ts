import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import {
  type HostFormSectionContext,
  type HostSavedHook,
  hostFormSectionKey,
} from '../../../composables/hosts/useHostForm'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeKeyAuthService } from '../../../services/keyauth/__tests__/FakeKeyAuthService'
import { keyAuthServiceKey } from '../../../services/keyauth/keyAuthService'
import KeyAuthSection from '../KeyAuthSection.vue'

const host = { id: 'h1', name: 'web-1', address: 'a', port: 22, user: 'u', tags: [] }

async function mountSection(service: FakeKeyAuthService) {
  const hooks: HostSavedHook[] = []
  const form: HostFormSectionContext = {
    onSaved: (hook) => hooks.push(hook),
    beforeSave: () => {},
    describeLogin: () => {},
  }
  const provide = {
    [keyAuthServiceKey as symbol]: service,
    [hostFormSectionKey as symbol]: form,
  }
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(KeyAuthSection, { props: { host }, global })
  await flushPromises()
  const save = async () => {
    for (const hook of hooks) await hook(host)
  }
  return { wrapper, save }
}

test('asks for the path only for a key, and saves it', async () => {
  const service = new FakeKeyAuthService()
  const { wrapper, save } = await mountSection(service)
  expect(wrapper.find('input[name="key-path"]').exists()).toBe(false)
  await wrapper.get('input[value="key"]').setValue()
  await wrapper.get('input[name="key-path"]').setValue('~/.ssh/id_ed25519')
  await save()
  expect(service.writes).toEqual([{ id: 'h1', method: 'key', keyPath: '~/.ssh/id_ed25519' }])
})

test('explains why the saved method could not be read', async () => {
  const service = new FakeKeyAuthService()
  const detail = 'database is locked'
  service.error = new Error(detail, { cause: { code: 'keyauth.storage', detail } })
  const { wrapper } = await mountSection(service)
  expect(wrapper.get('[role="alert"]').text()).toContain(detail)
  expect(wrapper.get('fieldset').attributes('disabled')).toBeDefined()
})
