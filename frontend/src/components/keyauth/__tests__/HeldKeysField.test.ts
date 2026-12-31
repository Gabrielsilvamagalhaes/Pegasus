import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { keyFailure } from '../../../services/keyauth/__tests__/FakeSshKeyService'
import { FakeUserAgentService } from '../../../services/keyauth/__tests__/FakeUserAgentService'
import { userAgentServiceKey } from '../../../services/keyauth/userAgentService'
import type { HeldKey, HeldKeyChoice } from '../../../types/keyauth/sshKey'
import HeldKeysField from '../HeldKeysField.vue'
import SigningNotice from '../SigningNotice.vue'

const any: HeldKeyChoice = { fingerprint: '', name: '' }

function heldKey(name: string, details: Partial<HeldKey> = {}): HeldKey {
  return { fingerprint: `SHA256:${name}`, algorithm: 'ssh-ed25519', bits: 0, name, ...details }
}

async function mountField(service: FakeUserAgentService, modelValue = any) {
  const provide = { [userAgentServiceKey as symbol]: service }
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(HeldKeysField, { props: { modelValue }, global })
  await flushPromises()
  return wrapper
}

test('shows what ssh-agent holds and takes a choice', async () => {
  const keys = [
    heldKey('ana'),
    heldKey('old', { algorithm: 'ssh-rsa', bits: 4096 }),
    heldKey('', { algorithm: 'sk-ssh-ed25519@openssh.com', fingerprint: 'SHA256:sk' }),
  ]
  const wrapper = await mountField(new FakeUserAgentService(keys))
  const text = wrapper.text()
  for (const part of [
    '3 keys in ssh-agent',
    'Any key it holds',
    'RSA 4096',
    'ED25519, security key',
  ])
    expect(text).toContain(part)
  expect(text).toContain('Key without a name')
  await wrapper.get('input[value="SHA256:ana"]').trigger('change')
  expect(wrapper.emitted('update:modelValue')).toEqual([
    [{ fingerprint: 'SHA256:ana', name: 'ana' }],
  ])
})

test('keeps a chosen key that is gone', async () => {
  const chosen = { fingerprint: 'SHA256:gone', name: 'gone@laptop' }
  const wrapper = await mountField(new FakeUserAgentService([heldKey('ana')]), chosen)
  const checked = wrapper
    .findAll<HTMLInputElement>('input')
    .filter(({ element }) => element.checked)
  expect(checked).toHaveLength(1)
  expect(wrapper.get('label').text()).toContain('gone@laptopNot in ssh-agent now')
  expect(wrapper.emitted('update:modelValue')).toBeUndefined()
})

test('warns of too many keys only when all are offered', async () => {
  const service = new FakeUserAgentService(
    ['a', 'b', 'c', 'd', 'e', 'f'].map((name) => heldKey(name)),
  )
  const wrapper = await mountField(service)
  expect(wrapper.text()).toContain('With 6, choose the right one.')
  await wrapper.setProps({ modelValue: { fingerprint: 'SHA256:a', name: 'a' } })
  expect(wrapper.text()).not.toContain('With 6')
})

test('says what is missing, and reads again', async () => {
  const service = new FakeUserAgentService()
  service.error = keyFailure('agent_missing')
  const wrapper = await mountField(service)
  expect(wrapper.get('[role="alert"]').text()).toContain('No ssh-agent found')
  service.error = null
  await wrapper.get('[name="read-held-keys"]').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('No keys in ssh-agent')
  expect(wrapper.text()).toContain('ssh-add ~/.ssh/id_ed25519')
})

test('the notice shows while ssh-agent waits, and cancels', async () => {
  const service = new FakeUserAgentService()
  const provide = { [userAgentServiceKey as symbol]: service }
  const wrapper = mount(SigningNotice, { global: { plugins: [createTranslations()], provide } })
  expect(wrapper.find('[role="status"]').exists()).toBe(false)
  service.announce(true)
  await flushPromises()
  expect(wrapper.text()).toContain('Touch your security key')
  await wrapper.get('[name="cancel-signing"]').trigger('click')
  expect(service.cancelled).toBe(1)
})
