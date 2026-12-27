import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, getActivePinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import { sudoServiceKey } from '../../../services/sudo/sudoService'
import type { Host } from '../../../types/hosts/host'
import { hostSectionFakes } from '../../hosts/__tests__/hostSectionFakes'
import HostEditor from '../../hosts/HostEditor.vue'

const password = '[name=saved-sudo-password]'
const deploy: Host = {
  id: 'b',
  name: 'web-1',
  address: '203.0.113.7',
  port: 22,
  user: 'deploy',
  tags: [],
}

async function mountEditor(host: Host, sudo = new FakeSudoService()) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const provide = {
    ...hostSectionFakes(),
    [hostServiceKey as symbol]: new FakeHostService([...savedHosts().slice(0, 1), deploy]),
    [sudoServiceKey as symbol]: sudo,
  }
  const global = { plugins: [pinia, createTranslations()], provide }
  const wrapper = mount(HostEditor, { props: { host }, global, attachTo: document.body })
  await flushPromises()
  const submit = async () => {
    await wrapper.get('form').trigger('submit')
    await flushPromises()
  }
  return { wrapper, sudo, submit }
}

test('keeps the password with the host, and says what can still capture it', async () => {
  const { wrapper, sudo, submit } = await mountEditor(deploy)
  expect(wrapper.text()).toContain('Kept in the keyring of your system')
  expect(wrapper.text()).toContain('Whatever runs in this account can still capture it')
  expect(wrapper.text()).toContain('your other terminals on the host')
  expect(wrapper.text()).toContain('cannot see sudo inside a script, an alias or a function')
  expect(wrapper.text()).toContain('(NOPASSWD)')
  await wrapper.get(password).setValue('s3cret')
  await submit()
  expect([...sudo.passwords]).toEqual([['b', 's3cret']])
  expect(JSON.stringify(getActivePinia()?.state.value) + wrapper.html()).not.toContain('s3cret')
  expect(wrapper.emitted('close')).toHaveLength(1)
})

test('nothing is saved unless the user types a password', async () => {
  const { sudo, submit } = await mountEditor(deploy)
  await submit()
  expect(sudo.passwords.size).toBe(0)
})

test('shows that one is saved, never which, and removes it', async () => {
  const sudo = new FakeSudoService()
  sudo.passwords.set('b', 's3cret')
  const { wrapper } = await mountEditor(deploy, sudo)
  expect(wrapper.text()).toContain('A sudo password is saved.')
  expect(wrapper.get<HTMLInputElement>(password).element.value).toBe('')
  await wrapper.get('[name=forget-sudo-password]').trigger('click')
  await flushPromises()
  expect(sudo.passwords.size).toBe(0)
  expect(wrapper.text()).not.toContain('A sudo password is saved.')
})

test('explains a password that is not one line', async () => {
  const { wrapper, sudo, submit } = await mountEditor(deploy)
  sudo.error = codedError('sudo.invalid_password')
  await wrapper.get(password).setValue('s3cret')
  await submit()
  expect(wrapper.text()).toContain('The sudo password was not saved: expected one line')
  expect(wrapper.emitted('close')).toBeUndefined()
})

test('a host that logs in as root has no such field', async () => {
  const { wrapper } = await mountEditor({ ...deploy, user: 'root' })
  expect(wrapper.find(password).exists()).toBe(false)
  expect(wrapper.text()).toContain('it needs no sudo password')
})
