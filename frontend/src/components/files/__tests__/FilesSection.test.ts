import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { fileCopy, filesError } from '../../../services/files/__tests__/FakeFilesService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useReconnectStore } from '../../../stores/reconnect/useReconnectStore'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import { useSidebarStore } from '../../../stores/window/useSidebarStore'
import { mountFiles } from './mountFiles'

enableAutoUnmount(afterEach)

const contents = { '/srv/app/a.conf': 'one', '/srv/b.sh': 'two', '/srv/c.tar.gz': '' }

test('shows the files of the tab in front as a tree', async () => {
  const { wrapper, rows, row, openRow } = await mountFiles(contents)
  expect(wrapper.get('h2').text()).toBe('web-1')
  expect(rows().map((item) => item.get('.name').text())).toEqual(['app', 'b.sh', 'c.tar.gz'])
  await openRow('app')
  expect(row('app').attributes('aria-expanded')).toBe('true')
  expect(row('a.conf').attributes()).toMatchObject({ 'aria-level': '2', 'aria-setsize': '1' })
  expect(row('b.sh').attributes('aria-expanded')).toBeUndefined()
})

test('marks links and the folder of the terminal, and shows no name that misleads', async () => {
  const { service, row, click, wrapper } = await mountFiles(contents)
  service.put('/srv/current/', '', { isLink: true })
  service.put('/srv/a\u202Efdp.exe')
  await click('[name=files-refresh]')
  expect(row('current').find('[aria-label=Link]').exists()).toBe(true)
  expect(wrapper.text()).toContain('a\uFFFDfdp.exe')
  useSessionDirectoryStore().note('a', '/srv/app')
  await flushPromises()
  expect(row('app').find('[aria-label="The terminal is in this folder"]').exists()).toBe(true)
  await click('[name=go-to-terminal-folder]')
  expect(row('a.conf').exists()).toBe(true)
})

test('each part of the path puts its folder at the top', async () => {
  const { wrapper, rows, service } = await mountFiles(contents)
  const parts = () => wrapper.findAll('[name=pick-root]')
  expect(parts().map((part) => part.text())).toEqual(['/', 'srv'])
  await parts()[0]?.trigger('click')
  await flushPromises()
  expect(rows().map((item) => item.get('.name').text())).toEqual(['srv'])
  service.failures.listFolder = filesError('no_permission', { path: '/' })
  await parts()[0]?.trigger('click')
  await flushPromises()
  expect(wrapper.get('[role=status]').text()).toContain('You have no permission for /.')
  await wrapper.get('[name=dismiss-files-notice]').trigger('click')
  expect(wrapper.find('[role=status]').exists()).toBe(false)
})

test('the keys go through the tree, and the menu key opens the menu', async () => {
  const { wrapper } = await mountFiles(contents)
  const tree = wrapper.get('[role=tree]')
  await tree.trigger('keydown', { key: 'ArrowDown' })
  await tree.trigger('keydown', { key: 'ArrowDown' })
  const current = document.getElementById(tree.attributes('aria-activedescendant') ?? '')
  expect(current?.textContent).toContain('b.sh')
  await tree.trigger('keydown', { key: 'F10', shiftKey: true })
  const menu = wrapper.get('[role=menu]')
  const names = wrapper.findAll('[role=menuitem]').map((item) => item.text())
  expect(names).toEqual([
    'Open',
    'Go to its folder in the terminal',
    'Copy path',
    'Download',
    'Rename',
    'Delete',
  ])
  expect(document.activeElement?.textContent?.trim()).toBe('Open')
  await menu.trigger('keydown', { key: 'ArrowUp' })
  expect(document.activeElement?.textContent?.trim()).toBe('Delete')
  await menu.trigger('keydown', { key: 'Escape' })
  expect(wrapper.find('[role=menu]').exists()).toBe(false)
})

test('a folder cannot be downloaded', async () => {
  const { wrapper, row, click, service } = await mountFiles(contents)
  await row('app').trigger('contextmenu', { clientX: 10, clientY: 10 })
  expect(wrapper.find('[name=entry-download]').exists()).toBe(false)
  await click('[name=close-entry-menu]')
  await row('b.sh').get('[name=entry-menu]').trigger('click')
  await click('[name=entry-download]')
  expect(service.calls.at(-1)).toBe('downloadFile a /srv/b.sh')
})

test('creates a file in the folder that is current', async () => {
  const { wrapper, openRow, click, service, kit } = await mountFiles(contents)
  await openRow('app')
  await click('[name=files-newFile]')
  expect(wrapper.text()).toContain('In /srv/app')
  await wrapper.get('[name=entry-name]').setValue('new.conf')
  await wrapper.get('dialog[open] form').trigger('submit')
  await flushPromises()
  expect(service.textOf('/srv/app/new.conf')).toBe('')
  expect(kit.buffers.at(-1)?.path).toBe('/srv/app/new.conf')
  expect(wrapper.find('dialog[open]').exists()).toBe(false)
})

test('renaming starts with the old name, and says when the new one is taken', async () => {
  const { wrapper, row, click } = await mountFiles(contents)
  await row('b.sh').get('[name=entry-menu]').trigger('click')
  await click('[name=entry-rename]')
  const field = wrapper.get<HTMLInputElement>('[name=entry-name]')
  expect([field.element.value, document.activeElement]).toEqual(['b.sh', field.element])
  await field.setValue('app')
  await wrapper.get('dialog[open] form').trigger('submit')
  await flushPromises()
  expect(wrapper.get('dialog[open]').text()).toContain('/srv/app already exists.')
})

test('a folder goes with its content only after that is ticked', async () => {
  const { wrapper, row, click, service } = await mountFiles(contents)
  await row('app').get('[name=entry-menu]').trigger('click')
  await click('[name=entry-delete]')
  expect(wrapper.get('dialog[open]').text()).toContain('/srv/app')
  expect(wrapper.get('dialog[open]').text()).toContain('cannot be undone')
  await click('[name=confirm-delete]')
  const confirm = wrapper.get('[name=confirm-delete]')
  expect(confirm.attributes('disabled')).toBeDefined()
  expect(service.textOf('/srv/app/a.conf')).toBe('one')
  await wrapper.get('[name=delete-content]').setValue(true)
  await click('[name=confirm-delete]')
  expect(service.textOf('/srv/app/a.conf')).toBeUndefined()
  expect(wrapper.find('dialog[open]').exists()).toBe(false)
})

test('asks before an upload replaces anything', async () => {
  const { wrapper, click, service } = await mountFiles(contents)
  service.offer = { id: 'o', names: ['b.sh', 'new'], taken: ['b.sh'] }
  await click('[name=files-upload]')
  expect(wrapper.get('dialog[open]').text()).toContain('/srv already has a file with this name:')
  await click('[name=upload-others]')
  expect(service.calls.at(-1)).toBe('startUpload o false')
})

test('shows how far a copy is, stops it, and shows what arrived', async () => {
  const { wrapper, click, service, rows } = await mountFiles(contents)
  service.copy(fileCopy({ name: 'a.iso', total: 3, done: 1 }))
  await flushPromises()
  expect(wrapper.text()).toContain('Uploading a.iso')
  expect(wrapper.text()).toContain('File 2 of 3, 512 bytes of 2.0 KB')
  await click('[name=cancel-copy]')
  expect(service.calls.at(-1)).toBe('cancelCopy copy-1')
  service.put('/srv/a.iso')
  service.copy(fileCopy({ name: 'a.iso', state: 'done', total: 3, done: 3 }))
  await flushPromises()
  expect(rows()).toHaveLength(4)
  expect(wrapper.text()).toContain('Uploaded 3 files')
  await click('[name=dismiss-copy]')
  expect(wrapper.text()).not.toContain('Uploaded')
})

test('says when a folder has more than it shows', async () => {
  const { wrapper, service, click } = await mountFiles(contents)
  service.listings['/srv'] = { isCut: true, unlisted: 1 }
  await click('[name=files-refresh]')
  expect(wrapper.text()).toContain('Only the first 3 entries show')
  expect(wrapper.text()).toContain('1 name cannot be shown')
})

test('draws only a part of a folder with thousands of files', async () => {
  const many = Array.from({ length: 5000 }, (_, index) => [`/srv/f${index}`, ''])
  const { rows } = await mountFiles(Object.fromEntries(many))
  expect(rows().length).toBeLessThan(100)
  expect(rows()[0]?.attributes('aria-setsize')).toBe('5000')
})

test('a server without SFTP says so and can be asked again', async () => {
  const { wrapper, service, terminal, tabs, click, rows } = await mountFiles(contents)
  service.failures.listFolder = filesError('no_sftp')
  tabs.activate(tabs.adopt(terminal, liveSession('b', { label: 'old-box' })))
  await flushPromises()
  expect(wrapper.text()).toContain('old-box does not share its files')
  service.failures = {}
  await click('[name=retry-files]')
  expect(rows()).toHaveLength(3)
})

test('without a live session it says why, and leads to the sessions', async () => {
  const { wrapper, terminal, tabs, click } = await mountFiles(contents)
  terminal.end('connection_lost', 'a')
  await flushPromises()
  expect(wrapper.text()).toContain('The session with web-1 ended')
  useReconnectStore().start(tabs.tabs[0]?.tabId ?? '')
  await flushPromises()
  expect(wrapper.text()).toContain('Connecting to web-1')
  tabs.showNewConnection()
  await flushPromises()
  expect(wrapper.text()).toContain('No session in front')
  await click('[name=show-sessions-list]')
  expect(useSidebarStore().view).toBe('sessions')
})

test('asks no server for its files before the view is on screen', async () => {
  const { service, terminal, tabs } = await mountFiles(contents)
  service.calls = []
  useSidebarStore().view = 'sessions'
  tabs.activate(tabs.adopt(terminal, liveSession('b')))
  await flushPromises()
  expect(service.calls).toEqual([])
})
