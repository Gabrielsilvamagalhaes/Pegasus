import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { chooseOption } from '../../../components/dropdown/__tests__/dropdownInTests'
import { createTranslations } from '../../../locales/createTranslations'
import {
  agentChange,
  FakeAgentChangesService,
} from '../../../services/agentchanges/__tests__/FakeAgentChangesService'
import { fileComparison } from '../../../services/linediff/__tests__/fileComparison'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import type { AgentChange } from '../../../types/agentchanges/agentChange'
import AgentChangesView from '../AgentChangesView.vue'

beforeEach(() => {
  setActivePinia(createPinia())
})

const nginx = agentChange()
const backup = agentChange({
  id: 2,
  hostId: 'db',
  hostName: 'db-1',
  path: '/opt/backup.sh',
  created: true,
})
const found = { exists: true, modifiedAt: 0, version: 'v2', effect: fileComparison() }

async function show(changes: AgentChange[], service = new FakeAgentChangesService(changes)) {
  const wrapper = mount(AgentChangesView, {
    props: { service, shown: true },
    global: { plugins: [createTranslations()] },
    attachTo: document.body,
  })
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  return { wrapper, service, click }
}

const failureOf = (code: string) =>
  new Error('failed', { cause: { code, detail: '', params: { path: '/etc/nginx/nginx.conf' } } })

test('lists the changes and shows the difference of the newest', async () => {
  const { wrapper } = await show([nginx, backup])
  expect(wrapper.findAll('[data-change]')).toHaveLength(2)
  expect(wrapper.get('article h2').text()).toBe('/etc/nginx/nginx.conf')
  expect(wrapper.get('article header p').text()).toContain('approved by you')
  expect(wrapper.get('.line.added').text()).toContain('listen 443;')
})

test('undoes and redoes a change', async () => {
  const { wrapper, service, click } = await show([nginx])
  await click('[name=turn-change]')
  expect(wrapper.get('[role=status]').text()).toContain('Undone.')
  expect(wrapper.get('[name=turn-change]').text()).toBe('Redo')
  await click('[name=turn-change]')
  expect(service.turns).toEqual([
    ['undo', 1, ''],
    ['redo', 1, ''],
  ])
})

test('asks before the change of somebody else is lost', async () => {
  const { wrapper, service, click } = await show([nginx])
  service.found = found
  await click('[name=turn-change]')
  expect(wrapper.text()).toContain('nginx.conf changed after the agent')
  await click('[name=keep-file]')
  expect(service.changes[0]?.undone).toBe(false)
  await click('[name=turn-change]')
  await click('[name=turn-anyway]')
  expect(service.turns.at(-1)).toEqual(['undo', 1, 'v2'])
  expect(service.changes[0]?.undone).toBe(true)
  expect(wrapper.find('[name=turn-anyway]').exists()).toBe(false)
})

test.each([
  [backup, true, 'Remove anyway'],
  [nginx, false, 'Create it again'],
  [{ ...nginx, undone: true }, true, 'Redo anyway'],
  [{ ...backup, undone: true }, true, 'Redo anyway'],
])('names what going on does', async (change, exists, text) => {
  const { wrapper, service, click } = await show([change])
  service.found = { ...found, exists }
  await click('[name=turn-change]')
  expect(wrapper.get('[name=turn-anyway]').text()).toBe(text)
})

test('says that a file was not changed, and when nobody can tell', async () => {
  const { wrapper, service, click } = await show([nginx])
  service.error = failureOf('files.not_writable')
  await click('[name=turn-change]')
  expect(wrapper.text()).toContain('nginx.conf was not changed')
  expect(wrapper.find('[name=connect-again]').exists()).toBe(false)
  await click('[name=close-failure]')
  service.error = failureOf('files.uncertain')
  await click('[name=turn-change]')
  expect(wrapper.text()).toContain('cannot tell')
  expect(wrapper.find('[name=connect-again]').exists()).toBe(true)
})

test('offers to connect, and nothing for a host that is gone', async () => {
  const saved = { ...nginx, reach: 'saved' as const }
  const { wrapper, service, click } = await show([saved])
  const store = useHostStore()
  const requested: string[] = []
  store.$onAction(({ name, args }) => {
    if (name === 'requestConnect') requested.push(args[0].id)
  })
  store.hosts = [{ id: 'web' } as (typeof store.hosts)[number]]
  expect(wrapper.find('[name=turn-change]').exists()).toBe(false)
  await click('[name=connect-to-turn]')
  expect(requested).toEqual(['web'])
  service.change([{ ...nginx, reach: 'gone' }])
  await flushPromises()
  expect(wrapper.find('header [name=connect-to-turn]').exists()).toBe(false)
  expect(wrapper.get('[role=status]').text()).toContain('no longer saved')
})

test('a new change does not take the place of the one that is shown', async () => {
  const { wrapper, service } = await show([nginx])
  service.change([backup, nginx])
  await flushPromises()
  expect(wrapper.findAll('[data-change]')).toHaveLength(2)
  expect(wrapper.get('article h2').text()).toBe('/etc/nginx/nginx.conf')
})

test('filters by host', async () => {
  const { wrapper } = await show([nginx, backup])
  await chooseOption(wrapper, 'changes-host', 'db-1')
  expect(wrapper.findAll('[data-change]')).toHaveLength(1)
  expect(wrapper.get('article h2').text()).toBe('/opt/backup.sh')
})

test('deletes the earlier versions after asking', async () => {
  const { wrapper, click } = await show([nginx, backup])
  await click('[name=ask-delete-versions]')
  expect(wrapper.text()).toContain('The 2 changes in the list')
  await click('[name=delete-versions]')
  expect(wrapper.text()).toContain('No agent has uploaded or edited a file')
})

test('goes from the list to a change and back in a narrow window', async () => {
  const { wrapper, click } = await show([nginx, backup])
  await click('[data-change="2"]')
  expect(wrapper.get('.panes').classes()).toContain('detail')
  await click('[name=all-changes]')
  expect(wrapper.get('.panes').classes()).not.toContain('detail')
})

test('leads to the audit log, and says when the list cannot be read', async () => {
  const service = new FakeAgentChangesService()
  service.listError = new Error('disk is gone')
  const { wrapper, click } = await show([], service)
  expect(wrapper.get('[role=alert]').text()).toContain('disk is gone')
  expect(wrapper.text()).not.toContain('No agent has')
  await click('[name=open-audit]')
  expect(useViewTabStore().views.map(({ kind }) => kind)).toEqual(['audit'])
})
