import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabClosingStore } from '../../../stores/files/useTabClosingStore'
import { useFontStore } from '../../../stores/fonts/useFontStore'
import { editorShares } from '../../../stores/window/useEditorShareStore'
import { mountFiles } from './mountFiles'

enableAutoUnmount(afterEach)

async function openFile(name = 'a.conf') {
  const mounted = await mountFiles({ '/srv/a.conf': 'one', '/srv/b.sh': 'two' })
  await mounted.openRow(name)
  const write = async (text: string) => {
    mounted.kit.write(`/srv/${name}`, text)
    await flushPromises()
  }
  const { wrapper } = mounted
  const card = () => wrapper.get('[role=alert]')
  return { ...mounted, write, card }
}

test('there is no editor before a file is opened', async () => {
  const { wrapper, openRow, kit } = await mountFiles({ '/srv/a.conf': 'one' })
  expect(wrapper.find('[role=tablist]').exists()).toBe(false)
  await openRow('a.conf')
  expect(wrapper.get('.path[title]').text()).toBe('/srv/a.conf')
  expect([kit.shown, kit.label]).toEqual([kit.buffers[0], 'Text of a.conf'])
})

test('a dot marks what is not saved, until the button or the keys save it', async () => {
  const { wrapper, write, click, service, kit } = await openFile()
  const save = () => wrapper.get('[name=save-file]').attributes('disabled')
  expect(save()).toBeDefined()
  await write('mine')
  expect(wrapper.find('[aria-label="Not saved"]').exists()).toBe(true)
  await click('[name=save-file]')
  expect([service.textOf('/srv/a.conf'), save()]).toEqual(['mine', ''])
  await write('more')
  kit.save()
  await flushPromises()
  expect(service.textOf('/srv/a.conf')).toBe('more')
  expect(wrapper.find('[aria-label="Not saved"]').exists()).toBe(false)
})

test('a tab for each file, with one in front', async () => {
  const { wrapper, openRow, click, kit } = await openFile()
  await openRow('b.sh')
  const tabs = () => wrapper.findAll('[name=show-file]')
  expect(tabs().map((tab) => tab.attributes('aria-selected'))).toEqual(['false', 'true'])
  await tabs()[0]?.trigger('click')
  await flushPromises()
  expect(kit.shown).toBe(kit.buffers[0])
  await click('[name=close-file]')
  expect(tabs().map((tab) => tab.text())).toEqual(['b.sh'])
})

test('closing asks when something is not saved', async () => {
  const { wrapper, write, click, service } = await openFile()
  await write('mine')
  await click('[name=close-file]')
  expect(wrapper.get('dialog[open]').text()).toContain('a.conf is not saved')
  await click('[name=keep-file]')
  expect(wrapper.find('[name=show-file]').exists()).toBe(true)
  await click('[name=close-file]')
  await click('[name=save-and-close]')
  expect(service.textOf('/srv/a.conf')).toBe('mine')
  expect(wrapper.find('[name=show-file]').exists()).toBe(false)
})

test('a file that is not saved by closing stays, and goes when that is wanted', async () => {
  const { wrapper, write, click, service, card } = await openFile()
  await write('mine')
  service.failures.saveFile = filesError('connection_lost')
  await click('[name=close-file]')
  await click('[name=save-and-close]')
  expect(card().text()).toContain('The connection was lost. Your text is still here.')
  await click('[name=close-file]')
  await click('[name=discard-file]')
  expect(wrapper.find('[name=show-file]').exists()).toBe(false)
  expect(service.textOf('/srv/a.conf')).toBe('one')
})

test('a change on the server can be looked at before mine goes over it', async () => {
  const { wrapper, write, click, service, kit, card } = await openFile()
  await write('mine')
  service.put('/srv/a.conf', 'theirs')
  await click('[name=save-file]')
  expect(card().text()).toContain('a.conf changed on the server')
  await click('[name=trouble-difference]')
  expect(kit.difference).toEqual({ path: '/srv/a.conf', theirs: 'theirs', mine: 'mine' })
  await wrapper.get('dialog[open] [name=close-dialog]').trigger('click')
  await flushPromises()
  expect(kit.difference).toBeNull()
  await click('[name=trouble-mine]')
  expect(service.textOf('/srv/a.conf')).toBe('mine')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
})

test.each([
  ['0', 'It belongs to root.'],
  ['1001', 'It belongs to user number 1001.'],
  ['', 'It belongs to another user.'],
])('without permission for a file of user %j the text can go elsewhere', async (owner, text) => {
  const { wrapper, write, click, service, card, clipboard } = await openFile()
  await write('mine')
  service.failures.saveFile = filesError('not_writable', { owner })
  await click('[name=save-file]')
  expect(card().text()).toContain(text)
  await click('[name=trouble-copyText]')
  expect(clipboard.text).toBe('mine')
  await click('[name=trouble-copyElsewhere]')
  await wrapper.get('[name=copy-path]').setValue('/srv/')
  expect(wrapper.get('[name=save-copy]').attributes('disabled')).toBeDefined()
  await wrapper.get('[name=copy-path]').setValue('/srv/copy.conf')
  await wrapper.get('dialog[open] form').trigger('submit')
  await flushPromises()
  expect(service.textOf('/srv/copy.conf')).toBe('mine')
  expect(wrapper.get('.path[title]').text()).toBe('/srv/copy.conf')
})

test('what is no text can be downloaded instead', async () => {
  const { openRow, service, card, click } = await openFile()
  service.failures.openFile = filesError('not_text', { size: '1503238553' })
  await openRow('b.sh')
  expect(card().text()).toContain('b.sh is not text')
  expect(card().text()).toContain('1.4 GB. Pegasus opens text files up to 2 MB.')
  await click('[name=trouble-download]')
  expect(service.calls.at(-1)).toBe('downloadFile a /srv/b.sh')
})

test('an unsaved text is still there after a reconnection, and can be saved', async () => {
  const { write, click, service, tabs, terminal, wrapper, kit } = await openFile()
  await write('mine')
  terminal.end('connection_lost', 'a')
  await flushPromises()
  const tabId = tabs.tabs[0]?.tabId ?? ''
  tabs.replaceSession(terminal, tabId, liveSession('next', { label: 'web-1' }))
  await flushPromises()
  expect(kit.shown).toBe(kit.buffers[0])
  expect(wrapper.find('[aria-label="Not saved"]').exists()).toBe(true)
  await click('[name=save-file]')
  expect(service.textOf('/srv/a.conf')).toBe('mine')
})

test('the tab asks before it closes over a text that is not saved', async () => {
  const { wrapper, write, click, tabs } = await openFile()
  await write('mine')
  useTabClosingStore().asked = tabs.tabs[0]?.tabId ?? null
  await flushPromises()
  expect(wrapper.get('dialog[open]').text()).toContain('/srv/a.conf')
  await click('[name=keep-tab]')
  expect(tabs.tabs).toHaveLength(1)
  useTabClosingStore().asked = tabs.tabs[0]?.tabId ?? null
  await flushPromises()
  await click('[name=discard-tab]')
  expect(tabs.tabs).toHaveLength(0)
})

test('the edge between editor and terminal moves by dragging and by keys', async () => {
  const { wrapper, shares } = await openFile()
  const handle = wrapper.get('[role=separator]')
  const frame = handle.element.parentElement as HTMLElement
  Object.defineProperty(frame, 'offsetHeight', { value: 600 })
  Object.defineProperty(frame.parentElement, 'offsetHeight', { value: 1000 })
  const share = () => handle.attributes('aria-valuenow')
  await handle.trigger('pointerdown', { button: 0, clientY: 600, pointerId: 1 })
  await handle.trigger('pointermove', { clientY: 500 })
  expect([share(), shares.saved]).toEqual(['50', null])
  await handle.trigger('pointerup')
  expect(shares.saved).toBe(50)
  await handle.trigger('keydown', { key: 'ArrowDown' })
  expect(share()).toBe('62')
  await handle.trigger('dblclick')
  expect(share()).toBe(String(editorShares.usual))
})

test('the editor follows the font that is drawn', async () => {
  const { kit } = await openFile()
  useFontStore().drawn = 'Cascadia Code'
  await flushPromises()
  expect(kit.fontsFollowed).toBe(1)
})
