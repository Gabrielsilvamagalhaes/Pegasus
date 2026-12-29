import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { commandHistoryServiceKey } from '../../../services/commandhistory/commandHistoryService'
import { hostSettingsSections } from '../../hosts/hostSettingsSections'
import CommandHistorySection from '../CommandHistorySection.vue'

const host = { id: 'a', name: 'web', address: 'web', port: 22, user: 'deploy', tags: [] }

async function mountSection(service: FakeCommandHistoryService | null) {
  const wrapper = mount(CommandHistorySection, {
    props: { host },
    global: {
      plugins: [createTranslations(), createPinia()],
      provide: { [commandHistoryServiceKey as symbol]: service },
    },
  })
  await flushPromises()
  return wrapper
}

test('tells how many commands are kept and forgets them', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['ls', 'df -h']
  const wrapper = await mountSection(service)
  expect(wrapper.get('[role=status]').text()).toBe('2 commands kept')
  await wrapper.get('[name=forget-commands]').trigger('click')
  await flushPromises()
  expect(wrapper.get('[role=status]').text()).toBe('No command kept')
  expect(wrapper.find('[name=forget-commands]').exists()).toBe(false)
  expect(service.commands.a).toBeUndefined()
})

test('explains a failure', async () => {
  const service = new FakeCommandHistoryService()
  const cause = { code: 'commandhistory.storage', detail: 'disk full' }
  service.error = new Error('x', { cause })
  const wrapper = await mountSection(service)
  expect(wrapper.get('[role=alert]').text()).toContain('could not be read or changed: disk full')
})

test('is part of the settings of a host, and shows nothing without its service', async () => {
  expect(hostSettingsSections).toContain(CommandHistorySection)
  expect((await mountSection(null)).text()).toBe('')
})
