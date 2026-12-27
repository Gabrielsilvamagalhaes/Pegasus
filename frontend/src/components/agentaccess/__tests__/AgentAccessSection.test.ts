import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeAgentAccessService } from '../../../services/agentaccess/__tests__/FakeAgentAccessService'
import { agentAccessServiceKey } from '../../../services/agentaccess/agentAccessService'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import type { Host } from '../../../types/hosts/host'
import { hostSectionFakes } from '../../hosts/__tests__/hostSectionFakes'
import HostEditor from '../../hosts/HostEditor.vue'

/** Mounts the real host form with the sections it has in the application. */
async function mountEditor(host: Host | null, access: FakeAgentAccessService | null) {
  const wrapper = mount(HostEditor, {
    props: { host },
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: {
        ...hostSectionFakes(),
        [hostServiceKey as symbol]: new FakeHostService(savedHosts()),
        [agentAccessServiceKey as symbol]: access,
      },
    },
  })
  await flushPromises()
  const submit = async () => {
    await wrapper.get('form').trigger('submit')
    await flushPromises()
  }
  return { wrapper, submit, toggle: () => wrapper.get<HTMLInputElement>('[name=allow-agent]') }
}

function firstHost(): Host {
  const [host] = savedHosts()
  if (!host) throw new Error('fixture is empty')
  return host
}

test('a new host is closed to the agent unless the user turns it on', async () => {
  const access = new FakeAgentAccessService()
  const { toggle, submit } = await mountEditor(null, access)
  expect(toggle().element.checked).toBe(false)
  await toggle().setValue(true)
  expect(access.writes).toEqual([])
  await submit()
  expect(access.writes).toEqual([{ id: 'created-1', allowed: true }])
})

test('editing shows the saved switch and saves it with the form', async () => {
  const access = new FakeAgentAccessService(['a'])
  const { wrapper, toggle, submit } = await mountEditor(firstHost(), access)
  expect(toggle().element.checked).toBe(true)
  await toggle().setValue(false)
  await submit()
  expect(access.allowed.has('a')).toBe(false)
  expect(wrapper.emitted('close')).toHaveLength(1)
})

test('a switch that cannot be read is disabled and explained', async () => {
  const access = new FakeAgentAccessService()
  access.error = new Error('x', { cause: { code: 'agentaccess.storage', detail: 'disk full' } })
  const { wrapper, toggle } = await mountEditor(firstHost(), access)
  expect(toggle().element.disabled).toBe(true)
  expect(wrapper.get('[role=alert]').text()).toBe(
    'The agent access of this host could not be read or saved: disk full',
  )
})

test('the form works without the service, and offers no switch', async () => {
  const { wrapper, submit } = await mountEditor(firstHost(), null)
  expect(wrapper.find('[name=allow-agent]').exists()).toBe(false)
  await submit()
  expect(wrapper.emitted('close')).toHaveLength(1)
})
