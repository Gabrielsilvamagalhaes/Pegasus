import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakeShellIntegrationService } from '../../../services/shellintegration/__tests__/FakeShellIntegrationService'
import { shellIntegrationServiceKey } from '../../../services/shellintegration/shellIntegrationService'
import { hostSettingsSections } from '../../hosts/hostSettingsSections'
import ShellIntegrationSection from '../ShellIntegrationSection.vue'

async function mountSection(service: FakeShellIntegrationService | null) {
  const [host] = savedHosts()
  const wrapper = mount(ShellIntegrationSection, {
    props: { host: host ?? { id: '', name: '', address: '', port: 22, user: '', tags: [] } },
    global: {
      plugins: [createTranslations()],
      provide: { [shellIntegrationServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  return { wrapper, toggle: () => wrapper.get<HTMLInputElement>('[name=shell-integration]') }
}

test('is on by default and turned off at once', async () => {
  const service = new FakeShellIntegrationService()
  const { toggle } = await mountSection(service)
  expect(toggle().element.checked).toBe(true)
  await toggle().setValue(false)
  await flushPromises()
  expect(service.off.size).toBe(1)
})

test('a change that failed is taken back and explained', async () => {
  const service = new FakeShellIntegrationService()
  const { wrapper, toggle } = await mountSection(service)
  const cause = { code: 'shellintegration.storage', detail: 'disk full' }
  service.error = new Error('x', { cause })
  await toggle().setValue(false)
  await flushPromises()
  expect(toggle().element.checked).toBe(true)
  expect(wrapper.get('[role=alert]').text()).toContain('could not be read or saved: disk full')
})

test('is part of the settings of a host, and shows nothing without its service', async () => {
  expect(hostSettingsSections).toContain(ShellIntegrationSection)
  expect((await mountSection(null)).wrapper.text()).toBe('')
})
