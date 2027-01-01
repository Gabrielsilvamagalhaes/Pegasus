import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import {
  agentsMdError,
  FakeAgentsMdService,
} from '../../../services/agentsmd/__tests__/FakeAgentsMdService'
import { agentsMdServiceKey } from '../../../services/agentsmd/agentsMdService'
import { FakeEditorKit } from '../../../services/files/__tests__/FakeEditorKit'
import { editorKitKey } from '../../../services/files/editorKit'
import { FakeHostImportService } from '../../../services/hostimport/__tests__/FakeHostImportService'
import { hostImportServiceKey } from '../../../services/hostimport/hostImportService'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import { hostSectionFakes } from '../../hosts/__tests__/hostSectionFakes'
import HostList from '../../hosts/HostList.vue'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'

enableAutoUnmount(afterEach)

const editor = '.agents-md'

/** The list of hosts beside the workspace, as in the window. Host "a" is db-1. */
async function mountWindow(service = new FakeAgentsMdService()) {
  const kit = new FakeEditorKit()
  const provide = {
    ...terminalFakes().provide,
    ...hostSectionFakes(),
    [hostImportServiceKey as symbol]: new FakeHostImportService(),
    [hostServiceKey as symbol]: new FakeHostService(savedHosts()),
    [agentsMdServiceKey as symbol]: service,
    [editorKitKey as symbol]: kit.load,
  }
  const window = defineComponent(() => () => [h(HostList), h(HostWorkspaceLayer)])
  const plugins = [createPinia(), createTranslations()]
  const wrapper = mount(window, { global: { plugins, provide }, attachTo: document.body })
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const write = async (text: string) => {
    kit.buffers.at(-1)?.write(text)
    await flushPromises()
  }
  return { wrapper, kit, service, click, write }
}

/** Opens the settings of db-1 and its AGENTS.md from there. */
async function mountEditor(service?: FakeAgentsMdService) {
  const mounted = await mountWindow(service)
  await mounted.click('[data-host=a] [name=edit]')
  await mounted.click('[name=edit-agents-md]')
  return mounted
}

test('writes the first rules of a host from its settings', async () => {
  const { wrapper, service, click, write } = await mountEditor()
  expect(wrapper.get(`${editor} h1`).text()).toBe('AGENTS.md for db-1')
  expect(wrapper.get('.host-layer.editor').attributes('inert')).toBeDefined()
  await write('# db-1\n\n- No restarts.')
  await click('[name=save-agents-md]')
  expect(service.texts.a).toBe('# db-1\n\n- No restarts.')
  expect(wrapper.find(editor).exists()).toBe(false)
  const section = wrapper.get('[name=edit-agents-md]').element.closest('section')
  expect(section?.textContent).toContain('Saved. The agent reads it before its next command.')
  expect(section?.textContent).toContain('- No restarts.')
  expect(wrapper.get('[name=edit-agents-md]').text()).toBe('Edit')
  expect(wrapper.get('.host-layer.editor').text()).not.toContain('Changes not saved')
})

test('offers an example for an empty file', async () => {
  const { wrapper, kit, click } = await mountEditor()
  const focused = kit.focused
  await click('[name=use-example]')
  expect(kit.focused).toBe(focused + 1)
  expect(kit.buffers[0]?.text).toMatch(/^# db-1\n/)
  expect(wrapper.find('[name=use-example]').exists()).toBe(false)
})

test('Ctrl+S saves, and Cancel gives up what was typed', async () => {
  const { wrapper, kit, service, click, write } = await mountEditor()
  await write('mine')
  kit.save()
  await flushPromises()
  expect([service.texts.a, wrapper.find(editor).exists()]).toEqual(['mine', false])
  await click('[name=edit-agents-md]')
  await write('other')
  await click('[name=cancel-agents-md]')
  expect([service.texts.a, wrapper.find(editor).exists()]).toEqual(['mine', false])
  expect(wrapper.text()).not.toContain('Saved. The agent')
})

test('does not save more than an agent gets', async () => {
  const { wrapper, write } = await mountEditor()
  await write('x'.repeat(17 * 1024))
  expect(wrapper.get('[name=save-agents-md]').attributes('disabled')).toBeDefined()
  expect(wrapper.get('.size.failure').text()).toBe('17.0 KB of 16 KB')
})

test('asks about a file that changed on the computer', async () => {
  const { wrapper, service, click, write } = await mountEditor()
  await write('mine')
  service.texts.a = 'theirs'
  await click('[name=save-agents-md]')
  expect(wrapper.get(`${editor} [role=alert]`).text()).toContain('changed on your computer')
  await click('[name=keep-mine]')
  expect(wrapper.find(`${editor} [role=alert]`).exists()).toBe(false)
  await click('[name=save-agents-md]')
  expect(service.texts.a).toBe('mine')
})

test('leads to a file that cannot be read, until it can', async () => {
  const service = new FakeAgentsMdService({ a: 'rules' })
  service.error = agentsMdError('not_text')
  const { wrapper, click } = await mountWindow(service)
  await click('[data-host=a] [name=edit]')
  expect(wrapper.text()).toContain('The agent can do nothing on this host.')
  expect(wrapper.text()).toContain('The file is not plain text in UTF-8.')
  await click('[name=show-agents-md]')
  expect(service.shown).toEqual(['a'])
  service.error = null
  await click('[name=reread-agents-md]')
  expect(wrapper.find('[name=reread-agents-md]').exists()).toBe(false)
  expect(wrapper.get('[name=edit-agents-md]').text()).toBe('Edit')
})

test('gives way to another host while nothing was typed', async () => {
  const { wrapper, click, write } = await mountEditor()
  await write('mine')
  await click('[data-host=b] [name=edit]')
  expect(wrapper.find(editor).exists()).toBe(true)
  await write('')
  await click('[data-host=a] [name=edit]')
  expect(wrapper.find(editor).exists()).toBe(false)
})

test('the question before a host is deleted names its file, which goes with it', async () => {
  const { wrapper, click } = await mountWindow(new FakeAgentsMdService({ a: 'rules' }))
  await click('[data-host=a] [name=delete]')
  expect(wrapper.get('[role=alertdialog]').text()).toContain(
    'Your AGENTS.md for it is deleted too.',
  )
  await click('[name=cancel-delete]')
  await click('[data-host=b] [name=delete]')
  expect(wrapper.get('[role=alertdialog]').text()).not.toContain('AGENTS.md')
})
