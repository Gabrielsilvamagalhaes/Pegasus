import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeForwardService } from '../../../services/forward/__tests__/FakeForwardService'
import { forwardServiceKey } from '../../../services/forward/forwardService'
import type { Forward } from '../../../types/forward/forward'
import HostForwardSettings from '../HostForwardSettings.vue'

const host = { id: 'h', name: 'web', address: 'web', port: 22, user: 'me', tags: [] }
const db: Forward = {
  id: 'f',
  hostId: 'h',
  label: 'db',
  localPort: 15432,
  remoteHost: '127.0.0.1',
  remotePort: 5432,
}

async function mountSettings(service = new FakeForwardService([db])) {
  const wrapper = mount(HostForwardSettings, {
    props: { host },
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: { [forwardServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  return { service, wrapper }
}

async function trigger(wrapper: VueWrapper, selector: string, event = 'click') {
  await wrapper.get(selector).trigger(event)
  await flushPromises()
}

test('shows the state of a forward and starts and stops it', async () => {
  const { wrapper } = await mountSettings()
  const row = () => wrapper.get('[data-forward="f"]').text()
  expect(row()).toContain('Stopped')
  expect(row()).toContain('127.0.0.1:15432')
  await trigger(wrapper, '[name="start-forward"]')
  expect(row()).toContain('Active')
  await trigger(wrapper, '[name="stop-forward"]')
  expect(row()).toContain('Stopped')
})

test('names the port that is already in use', async () => {
  const { service, wrapper } = await mountSettings()
  const cause = { code: 'forward.port_in_use', detail: 'busy', params: { port: '15432' } }
  service.error = new Error('busy', { cause })
  await trigger(wrapper, '[name="start-forward"]')
  expect(wrapper.get('[role="alert"]').text()).toContain('15432 is already in use')
  expect(wrapper.get('[role="status"]').text()).toBe('Failed')
})

test('adds, changes and removes a forward', async () => {
  const { service, wrapper } = await mountSettings()
  await wrapper.get('[name="label"]').setValue('web')
  await wrapper.get('[name="localPort"]').setValue('8080')
  await wrapper.get('[name="remotePort"]').setValue('0')
  await trigger(wrapper, 'form', 'submit')
  expect(wrapper.get('form [role="alert"]').text()).toContain('"0"')
  await wrapper.get('[name="remotePort"]').setValue('80')
  await trigger(wrapper, 'form', 'submit')
  expect(service.forwards.map((forward) => forward.label)).toEqual(['db', 'web'])
  await trigger(wrapper, '[name="edit-forward"]')
  await wrapper.get('[name="label"]').setValue('database')
  await trigger(wrapper, 'form', 'submit')
  expect(wrapper.text()).toContain('database')
  await trigger(wrapper, '[name="remove-forward"]')
  expect(wrapper.find('[data-forward="f"]').exists()).toBe(false)
})
