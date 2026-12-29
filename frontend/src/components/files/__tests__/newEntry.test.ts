import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { useFolderTreeStore } from '../../../stores/files/useFolderTreeStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { mountFiles } from './mountFiles'

enableAutoUnmount(afterEach)

const contents = { '/srv/app/a.conf': 'one', '/srv/b.sh': 'two' }

async function mountTree() {
  const mounted = await mountFiles(contents)
  const { wrapper } = mounted
  const field = () => wrapper.get<HTMLInputElement>('[name=new-entry-name]')
  const press = async (key: string) => {
    await field().trigger('keydown', { key })
    await flushPromises()
  }
  const isAsking = () => wrapper.find('[name=new-entry-name]').exists()
  const created = () => mounted.service.calls.filter((call) => call.startsWith('create'))
  return { ...mounted, field, press, isAsking, created }
}

test('a right-click on a folder creates a file in it, and the editor opens it', async () => {
  const { row, click, field, press, isAsking, service, kit, wrapper } = await mountTree()
  await row('app').trigger('contextmenu', { clientX: 10, clientY: 10 })
  const items = wrapper.findAll('[role=menuitem]').map((item) => item.text())
  expect(items.slice(0, 3)).toEqual(['New file', 'New folder', 'Open'])
  await click('[name=entry-newFile]')
  expect(document.activeElement).toBe(field().element)
  await field().setValue('new.conf')
  await press('Enter')
  expect(service.textOf('/srv/app/new.conf')).toBe('')
  expect(kit.buffers.at(-1)?.path).toBe('/srv/app/new.conf')
  expect(isAsking()).toBe(false)
})

test('a file has no items to create, and empty space has only those', async () => {
  const { row, click, field, press, wrapper, created } = await mountTree()
  await row('b.sh').trigger('contextmenu')
  expect(wrapper.find('[name=entry-newFile]').exists()).toBe(false)
  await click('[name=close-entry-menu]')
  await wrapper.get('[role=tree]').trigger('contextmenu')
  const items = wrapper.findAll('[role=menuitem]').map((item) => item.text())
  expect(items).toEqual(['New file', 'New folder'])
  await click('[name=folder-newFolder]')
  await field().setValue('logs')
  await press('Enter')
  expect(created()).toEqual(['createFolder a /srv logs'])
  expect(document.activeElement).toBe(wrapper.get('[role=tree]').element)
})

test('the line that says a folder is empty creates in that folder', async () => {
  const { service, click, openRow, rows, field, press, created } = await mountTree()
  service.put('/srv/void/')
  await click('[name=files-refresh]')
  await openRow('void')
  await rows()
    .find((item) => item.text() === 'This folder is empty')
    ?.trigger('contextmenu')
  await click('[name=folder-newFile]')
  await field().setValue('a')
  await press('Enter')
  expect(created()).toEqual(['createFile a /srv/void a'])
})

test('the buttons at the top create in the folder that is current', async () => {
  const { openRow, click, field, press, created } = await mountTree()
  await openRow('app')
  await click('[name=files-newFolder]')
  await field().setValue('sub')
  await press('Enter')
  expect(created()).toEqual(['createFolder a /srv/app sub'])
})

test('unfolds the way to the current folder when another one is at the top', async () => {
  const { openRow, click, wrapper, field, press, created } = await mountTree()
  await openRow('app')
  await wrapper.get('[name=pick-root]').trigger('click')
  await flushPromises()
  await click('[name=files-newFile]')
  await field().setValue('x')
  await press('Enter')
  expect(created()).toEqual(['createFile a /srv/app x'])
})

test('creates at the top when the current folder is not under it', async () => {
  const { openRow, click, wrapper, field, press, created } = await mountTree()
  await openRow('app')
  useFolderTreeStore().treeOf(useTabStore().tabs[0] as SessionTab).root = '/srv/app'
  useFolderTreeStore().treeOf(useTabStore().tabs[0] as SessionTab).current = '/srv/b.sh'
  await flushPromises()
  expect(wrapper.text()).toContain('a.conf')
  await click('[name=files-newFile]')
  await field().setValue('x')
  await press('Enter')
  expect(created()).toEqual(['createFile a /srv/app x'])
})

test('says what is wrong with a name, and creates nothing with it', async () => {
  const { click, field, press, isAsking, created, wrapper } = await mountTree()
  await click('[name=files-newFile]')
  await field().setValue('b.sh')
  expect(wrapper.get('[role=tree]').text()).toContain('b.sh already exists in this folder.')
  expect(field().attributes('aria-invalid')).toBe('true')
  await press('Enter')
  await field().setValue('a//b')
  expect(wrapper.get('[role=tree]').text()).toContain('No file can have this name.')
  await press('Enter')
  await field().setValue('conf.d/ssl/a')
  expect(wrapper.get('[role=tree]').text()).toContain('Also creates the folders conf.d/ssl.')
  expect([created(), isAsking()]).toEqual([[], true])
  await press('Escape')
  expect([created(), isAsking()]).toEqual([[], false])
})

test('keeps the name when the server refuses, until it is given up', async () => {
  const { click, field, press, isAsking, service, wrapper, created } = await mountTree()
  service.failures.createFile = filesError('no_permission', { path: '/srv/x' })
  await click('[name=files-newFile]')
  await field().setValue('x')
  await press('Enter')
  expect(wrapper.get('[role=tree]').text()).toContain('You have no permission for /srv/x.')
  expect(field().element.value).toBe('x')
  field().element.blur()
  await flushPromises()
  expect([created().length, isAsking()]).toEqual([1, false])
})

test('a click elsewhere creates what has a name and drops what has none', async () => {
  const { click, field, isAsking, created } = await mountTree()
  await click('[name=files-newFile]')
  field().element.blur()
  await flushPromises()
  expect([created(), isAsking()]).toEqual([[], false])
  await click('[name=files-newFile]')
  await field().setValue('x')
  field().element.blur()
  await flushPromises()
  expect([created(), isAsking()]).toEqual([['createFile a /srv x'], false])
})

test('a name that goes out of sight or loses its tab is not an answer', async () => {
  const { click, field, created, wrapper } = await mountTree()
  await click('[name=files-newFile]')
  await field().setValue('x')
  wrapper.unmount()
  await flushPromises()
  expect(created()).toEqual([])
})
