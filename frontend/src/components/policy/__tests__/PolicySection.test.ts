import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import { policyServiceKey } from '../../../services/policy/policyService'
import type { Host } from '../../../types/hosts/host'
import { hostSettingsSections } from '../../hosts/hostSettingsSections'
import PolicySection from '../PolicySection.vue'

const host: Host = { id: 'b', name: 'web-1', address: '10.0.0.2', port: 22, user: 'me', tags: [] }

async function mountSection(service: FakePolicyService | null) {
  const wrapper = mount(PolicySection, {
    props: { host },
    global: {
      plugins: [createTranslations()],
      provide: { [policyServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  const level = (value: string) => wrapper.get<HTMLInputElement>(`input[value=${value}]`)
  return { wrapper, level }
}

test('starts with the allowlist and changes the level at once', async () => {
  const service = new FakePolicyService()
  const { wrapper, level } = await mountSection(service)
  expect(level('allowlist').element.checked).toBe(true)
  await level('automatic').setValue()
  await flushPromises()
  expect(service.policies.b?.level).toBe('automatic')
  expect(level('automatic').element.checked).toBe(true)
  expect(wrapper.find('textarea').exists()).toBe(false)
})

test('a level that was refused is taken back and explained', async () => {
  const service = new FakePolicyService()
  const { wrapper, level } = await mountSection(service)
  const cause = {
    code: 'policy.automatic_unavailable',
    detail: 'x',
    params: { value: 'automatic' },
  }
  service.error = new Error('x', { cause })
  await level('automatic').setValue()
  await flushPromises()
  expect(level('automatic').element.checked).toBe(false)
  expect(level('allowlist').element.checked).toBe(true)
  expect(wrapper.get('[role=alert]').text()).toContain(
    'its login user is root, or not a common account name',
  )
})

test('automatic cannot be chosen for a user that can be root, and a new user reads the policy again', async () => {
  const service = new FakePolicyService()
  const { wrapper, level } = await mountSection(service)
  expect(level('automatic').element.disabled).toBe(false)
  expect(wrapper.text()).toContain('rights of root (uid 0) under another name')
  expect(wrapper.text()).toContain('functions or a PATH on the host')
  service.canBeAutomatic = false
  await wrapper.setProps({ host: { ...host, user: 'root:x' } })
  await flushPromises()
  expect(level('automatic').element.disabled).toBe(true)
  expect(wrapper.text()).toContain('it is root, or not a common account name')
})

test.each<Partial<Host>>([{ user: 'x' }, { address: '10.0.0.9' }, { port: 2200 }])(
  'another login (%o) shows the list as it is by then',
  async (change) => {
    const service = new FakePolicyService()
    const { wrapper } = await mountSection(service)
    service.policies.b = { level: 'allowlist', allowlist: ['ls'] }
    await wrapper.setProps({ host: { ...host, ...change } })
    await flushPromises()
    expect(wrapper.get<HTMLTextAreaElement>('textarea').element.value).toBe('ls')
    expect(wrapper.text()).toContain('Changing the address, port or user of the host removes')
  },
)

test('edits and restores the allowlist', async () => {
  const service = new FakePolicyService()
  const { wrapper } = await mountSection(service)
  const typed = wrapper.get<HTMLTextAreaElement>('textarea')
  expect(typed.element.value).toBe('ls\npwd')
  await typed.setValue('ls\ndocker ps')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(service.policies.b?.allowlist).toEqual(['ls', 'docker ps'])
  await wrapper.get('[name=restore]').trigger('click')
  await flushPromises()
  expect(typed.element.value).toBe('ls\npwd')
})

test('an entry that was refused stays on screen and is named', async () => {
  const service = new FakePolicyService()
  const { wrapper } = await mountSection(service)
  const cause = { code: 'policy.invalid_entry', detail: 'x', params: { value: 'ls; {rm}' } }
  service.error = new Error('x', { cause })
  await wrapper.get('textarea').setValue('ls; {rm}')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(wrapper.get('textarea').element.value).toBe('ls; {rm}')
  expect(wrapper.get('[role=alert]').text()).toContain('Invalid entry "ls; {rm}"')
})

test('is part of the settings of a host, and shows nothing without its service', async () => {
  expect(hostSettingsSections).toContain(PolicySection)
  expect((await mountSection(null)).wrapper.text()).toBe('')
})
