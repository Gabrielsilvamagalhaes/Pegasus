import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  agentChange,
  FakeAgentChangesService,
} from '../../../services/agentchanges/__tests__/FakeAgentChangesService'
import { fileComparison } from '../../../services/linediff/__tests__/fileComparison'
import type { AgentChange } from '../../../types/agentchanges/agentChange'
import AgentChangesView from '../AgentChangesView.vue'

beforeEach(() => {
  setActivePinia(createPinia())
})

const inFolder = (id: number, name: string, over: Partial<AgentChange> = {}): AgentChange =>
  agentChange({ id, path: `/srv/public/${name}`, batch: 'b', batchFolder: '/srv/public', ...over })
const page = inFolder(1, 'index.html')
const icon = inFolder(2, 'icons/a.svg', { created: true, size: 2048 })
const tour = inFolder(3, 'tour.mp4', { hasLines: false, missing: 'too_large', canTurn: false })

async function show(changes: AgentChange[]) {
  const service = new FakeAgentChangesService(changes)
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

test('shows a copied folder as one entry with its files', async () => {
  const { wrapper, click } = await show([page, icon, tour])
  expect(wrapper.findAll('.row')).toHaveLength(1)
  expect(wrapper.get('[data-batch=b]').text()).toContain('Folder, 3 files')
  expect(wrapper.get('article h2').text()).toBe('/srv/public')
  expect(wrapper.get('article header p').text()).toContain('2 files overwritten. 1 new.')
  expect(wrapper.get('[role=status]').text()).toBe(
    'Undo puts back 1 file and removes 1 new. tour.mp4 cannot be undone: its earlier version was too large to keep.',
  )
  expect(wrapper.get('[data-file="icons/a.svg"]').text()).toContain('New file')
  await click('[data-file="index.html"]')
  expect(wrapper.get('.line.added').text()).toContain('listen 443;')
})

test('undoes and redoes the folder', async () => {
  const { wrapper, click } = await show([page, icon])
  await click('[name=undo-folder]')
  expect(wrapper.get('[data-batch=b]').text()).toContain('Undone')
  expect(wrapper.get('[role=status]').text()).toBe(
    'Undone. Earlier files put back: 1. New files removed: 1. Folders that are empty now stay.',
  )
  expect(wrapper.find('[name=undo-folder]').exists()).toBe(false)
  await click('[name=redo-folder]')
  expect(wrapper.find('[name=redo-folder]').exists()).toBe(false)
})

test('names the files that somebody changed since, and undoes one alone after asking', async () => {
  const { wrapper, service, click } = await show([page, icon])
  service.changedPaths = [page.path]
  await click('[name=undo-folder]')
  expect(wrapper.get('[role=alert]').text()).toContain('index.html was left as it is')
  expect(service.changes.map(({ undone }) => undone)).toEqual([false, true])
  service.found = { exists: true, modifiedAt: 0, version: 'v2', effect: fileComparison() }
  await click('[data-file="index.html"]')
  await click('[name=turn-file]')
  await click('[name=turn-anyway]')
  expect(service.changes.every(({ undone }) => undone)).toBe(true)
})

test('tells why a folder could not be undone, and offers to connect', async () => {
  const { wrapper, service, click } = await show([page])
  service.error = new Error('failed', { cause: { code: 'agentchanges.not_connected', detail: '' } })
  await click('[name=undo-folder]')
  expect(wrapper.get('[role=alert]').text()).toContain('You are not connected')
  service.change([{ ...page, reach: 'saved' }])
  await flushPromises()
  expect(wrapper.get('[name=connect-to-turn]').text()).toBe('Connect to undo')
  service.change([{ ...page, reach: 'gone' }])
  await flushPromises()
  expect(wrapper.find('[name=connect-to-turn]').exists()).toBe(false)
  expect(wrapper.get('[role=status]').text()).toContain('no longer saved')
})
