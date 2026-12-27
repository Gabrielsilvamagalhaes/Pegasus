import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeHostKeyService } from '../../../services/hostkey/__tests__/FakeHostKeyService'
import { hostKeyServiceKey } from '../../../services/hostkey/hostKeyService'
import type { Host } from '../../../types/hosts/host'
import { hostSettingsSections } from '../../hosts/hostSettingsSections'
import HostKeySettings from '../HostKeySettings.vue'

const host: Host = { id: 'a', name: 'db', address: '10.0.0.1', port: 22, user: 'root', tags: [] }

async function mountSettings(service: FakeHostKeyService | null) {
  const provide = service ? { [hostKeyServiceKey as symbol]: service } : {}
  const wrapper = mount(HostKeySettings, {
    props: { host },
    global: { plugins: [createTranslations()], provide },
  })
  await flushPromises()
  const click = async (name: string) => {
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  return { wrapper, click }
}

function serviceWithKey(): FakeHostKeyService {
  const service = new FakeHostKeyService()
  service.store(host, { algorithm: 'ssh-ed25519', fingerprint: 'SHA256:old' })
  return service
}

test('forgets the stored key only after a confirmation', async () => {
  const service = serviceWithKey()
  const { wrapper, click } = await mountSettings(service)
  expect(wrapper.get('.key').text()).toBe('ssh-ed25519 SHA256:old')
  await click('replace-key')
  await click('keep-key')
  expect(service.stored.size).toBe(1)
  await click('replace-key')
  await click('forget-key')
  expect(service.stored.size).toBe(0)
  expect(wrapper.text()).toContain('No key is stored for 10.0.0.1:22.')
})

test('keeps showing the key when it could not be forgotten', async () => {
  const service = serviceWithKey()
  const { wrapper, click } = await mountSettings(service)
  await click('replace-key')
  service.error = new Error('x', { cause: { code: 'hostkey.storage', detail: 'disk full' } })
  await click('forget-key')
  expect(wrapper.get('[role=alert]').text()).toContain('disk full')
  expect(wrapper.get('.key').text()).toContain('SHA256:old')
})

test('an unreadable key can be forgotten, and stays forgettable when that fails', async () => {
  const service = new FakeHostKeyService()
  const failWith = (code: string) => new Error('x', { cause: { code, detail: 'why' } })
  service.error = failWith('hostkey.unreadable')
  const { wrapper, click } = await mountSettings(service)
  expect(wrapper.get('[role=alert]').text()).toContain('cannot be read')
  await click('replace-key')
  service.error = failWith('hostkey.storage')
  await click('forget-key')
  expect(wrapper.find('[name=forget-key]').exists()).toBe(true)
  service.error = null
  await click('forget-key')
  expect(wrapper.text()).toContain('No key is stored for 10.0.0.1:22.')
  expect(wrapper.find('[name=forget-key]').exists()).toBe(false)
})

test('a storage failure offers nothing to forget', async () => {
  const service = new FakeHostKeyService()
  service.error = new Error('x', { cause: { code: 'hostkey.storage', detail: 'disk full' } })
  const { wrapper } = await mountSettings(service)
  expect(wrapper.find('[name=replace-key]').exists()).toBe(false)
})

test('is a section of the host settings, and shows nothing without the service', async () => {
  expect(hostSettingsSections).toContain(HostKeySettings)
  expect((await mountSettings(null)).wrapper.find('section').exists()).toBe(false)
})
