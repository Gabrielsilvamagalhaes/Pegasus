import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { type HostSavedHook, hostFormSectionKey } from '../../../composables/hosts/useHostForm'
import { createTranslations } from '../../../locales/createTranslations'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import { policyServiceKey } from '../../../services/policy/policyService'
import type { Host } from '../../../types/hosts/host'
import { hostPolicySections } from '../../hosts/hostFormSections'
import PolicySection from '../PolicySection.vue'

const host: Host = { id: 'b', name: 'web-1', address: '10.0.0.2', port: 22, user: 'me', tags: [] }

/** The section in a host form, and `submit`, which saves that form. */
async function mountSection(service: FakePolicyService | null, shown: Host | null = host) {
  const hooks: HostSavedHook[] = []
  const form = {
    onSaved: (hook: HostSavedHook) => hooks.push(hook),
    beforeSave: () => {},
    describeLogin: () => {},
  }
  const wrapper = mount(PolicySection, {
    props: { host: shown },
    global: {
      plugins: [createTranslations()],
      provide: { [policyServiceKey as symbol]: service, [hostFormSectionKey as symbol]: form },
    },
  })
  await flushPromises()
  const level = (value: string) => wrapper.get<HTMLInputElement>(`input[value=${value}]`)
  const submit = async () => {
    for (const hook of hooks) await hook(host)
    await flushPromises()
  }
  return { wrapper, level, submit }
}

test('starts with the allowlist and saves a new level with the host', async () => {
  const service = new FakePolicyService()
  const { wrapper, level, submit } = await mountSection(service)
  expect(level('allowlist').element.checked).toBe(true)
  await level('automatic').setValue()
  await wrapper.get('[name=accept-auto-mode]').trigger('click')
  expect(wrapper.find('textarea').exists()).toBe(false)
  expect(service.policies).toEqual({})
  await submit()
  expect(service.policies.b?.level).toBe('automatic')
  expect(level('automatic').element.checked).toBe(true)
})

test('auto mode tells its risks first, and is not saved unless the user accepts them', async () => {
  const service = new FakePolicyService()
  const { wrapper, level, submit } = await mountSection(service)
  const dialog = wrapper.get<HTMLDialogElement>('dialog')
  expect(dialog.element.open).toBe(false)
  await level('automatic').setValue()
  expect(dialog.element.open).toBe(true)
  expect(dialog.text()).toContain('Turn on auto mode for web-1?')
  expect(dialog.text()).toContain('It can break or delete things.')
  await submit()
  expect(service.policies).toEqual({})
  await wrapper.get('[name=refuse-auto-mode]').trigger('click')
  expect(dialog.element.open).toBe(false)
  expect(level('allowlist').element.checked).toBe(true)
  expect(wrapper.find('textarea').exists()).toBe(true)
  await submit()
  expect(service.policies).toEqual({})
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
  const { wrapper, submit } = await mountSection(service)
  const typed = wrapper.get<HTMLTextAreaElement>('textarea')
  expect(typed.element.value).toBe('ls\npwd')
  await typed.setValue('ls\ndocker ps')
  await submit()
  expect(service.policies.b?.allowlist).toEqual(['ls', 'docker ps'])
  await wrapper.get('[name=restore]').trigger('click')
  await flushPromises()
  expect(typed.element.value).toBe('ls\npwd')
})

test('a policy that cannot be read is explained, and offers nothing to change', async () => {
  const service = new FakePolicyService()
  service.error = new Error('x', { cause: { code: 'policy.storage', detail: 'disk full' } })
  const { wrapper } = await mountSection(service)
  expect(wrapper.get('[role=alert]').text()).toContain('could not be read or saved: disk full')
  expect(wrapper.find('input').exists()).toBe(false)
})

test('is part of the form of a saved host, and shows nothing without its service', async () => {
  expect(hostPolicySections).toContain(PolicySection)
  expect((await mountSection(null)).wrapper.text()).toBe('')
  expect((await mountSection(new FakePolicyService(), null)).wrapper.text()).toBe('')
})
