import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  FakeSystemdService,
  systemdError,
  systemdUnit,
} from '../../../services/systemd/__tests__/FakeSystemdService'
import { useSystemdPanelStore } from '../../../stores/systemd/useSystemdPanelStore'
import { mountSystemd } from './mountSystemd'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

test('a server with another init says so, without a way to try again', async () => {
  const systemd = new FakeSystemdService()
  systemd.error = systemdError('not_systemd')
  const { wrapper } = await mountSystemd([], systemd)
  expect(wrapper.get('h3').text()).toBe('This server does not use systemd')
  expect(wrapper.find('[name=retry-services]').exists()).toBe(false)
})

test('a failure can be tried again', async () => {
  const systemd = new FakeSystemdService()
  systemd.error = systemdError('refused', { message: 'Access denied' })
  const { wrapper, click } = await mountSystemd([systemdUnit('nginx')], systemd)
  expect(wrapper.text()).toContain('systemd says: Access denied')
  systemd.error = null
  await click('[name=retry-services]')
  expect(wrapper.find('[data-service=nginx]').exists()).toBe(true)
})

test('refresh reads again and keeps what was typed', async () => {
  const { wrapper, systemd, click } = await mountSystemd([systemdUnit('nginx')])
  expect(wrapper.get('h2').text()).toBe('Services on web-1')
  expect(wrapper.get('.heading').text()).toContain('systemd 255')
  await wrapper.get('[name=service-filter]').setValue('ngi')
  await click('[name=refresh-services]')
  expect(systemd.asked).toEqual(['s-web', 's-web'])
  expect(wrapper.get<HTMLInputElement>('[name=service-filter]').element.value).toBe('ngi')
})

test('a session that ended says how to go on, and the panel closes', async () => {
  const { wrapper, terminal, click } = await mountSystemd()
  terminal.end('exited', 's-web')
  await flushPromises()
  expect(wrapper.get('h3').text()).toBe('The session with web-1 ended')
  await click('[name=close-services]')
  expect(useSystemdPanelStore().isOpen).toBe(false)
  expect(wrapper.find('aside').exists()).toBe(false)
})
