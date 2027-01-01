import { expect, test } from 'vitest'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import { useEntryNaming } from '../useEntryNaming'
import { withFiles } from './withSetup'

async function openNaming() {
  const reach = withFiles({ '/srv/app/a.conf': 'x' }, useEntryNaming)
  await reach.reader.openRoot('')
  return { ...reach, naming: reach.tested, files: useOpenFilesStore() }
}

test('a new file is shown in the tree and opened', async () => {
  const { naming, reader, files, tab } = await openNaming()
  naming.ask({ kind: 'file', folder: '/srv/app', path: '' })
  await naming.answer('b.conf')
  expect(naming.question.value).toBeNull()
  expect(reader.tree.value.current).toBe('/srv/app/b.conf')
  expect(reader.tree.value.folders.get('/srv/app')?.entries).toHaveLength(2)
  expect(files.shownIn(tab().tabId)?.path).toBe('/srv/app/b.conf')
})

test('a new folder opens no editor', async () => {
  const { naming, service, files, tab } = await openNaming()
  naming.ask({ kind: 'folder', folder: '/srv', path: '' })
  await naming.answer('logs')
  expect(service.calls).toContain('createFolder a /srv logs')
  expect(files.filesOf(tab().tabId)).toEqual([])
})

test('an open file follows the new name of its folder', async () => {
  const { naming, texts, files, tab, reader } = await openNaming()
  await texts.open(tab().tabId, '/srv/app/a.conf')
  naming.ask({ kind: 'rename', folder: '/srv', path: '/srv/app' })
  await naming.answer('web')
  expect(files.filesOf(tab().tabId)[0]?.path).toBe('/srv/web/a.conf')
  expect(reader.tree.value.current).toBe('/srv/web')
})

test('a refused name keeps the question open, and the same name changes nothing', async () => {
  const { naming, service } = await openNaming()
  naming.ask({ kind: 'folder', folder: '/srv', path: '' })
  await naming.answer('app')
  expect([naming.failure.value?.code, naming.isBusy.value]).toEqual(['files.exists', false])
  expect(naming.question.value).not.toBeNull()
  naming.ask({ kind: 'rename', folder: '/srv', path: '/srv/app' })
  expect(naming.failure.value).toBeNull()
  service.calls = []
  await naming.answer('app')
  expect([service.calls, naming.question.value]).toEqual([[], null])
})

test('a new entry unfolds its folder and starts without a name', async () => {
  const { naming, reader } = await openNaming()
  naming.draft.value = 'left over'
  naming.ask({ kind: 'file', folder: '/srv/app', path: '' })
  expect(naming.newEntry.value).toEqual({ kind: 'file', folder: '/srv/app' })
  expect(naming.draft.value).toBe('')
  expect(reader.tree.value.unfolded.has('/srv/app')).toBe(true)
  naming.cancel()
  expect(naming.newEntry.value).toBeNull()
  naming.ask({ kind: 'rename', folder: '/srv', path: '/srv/app' })
  expect(naming.newEntry.value).toBeNull()
})

test('a name with folders in it shows all that is new', async () => {
  const { naming, reader } = await openNaming()
  naming.ask({ kind: 'folder', folder: '/srv', path: '' })
  await naming.answer('conf.d/ssl')
  const { folders, current } = reader.tree.value
  expect(folders.get('/srv')?.entries.map(({ name }) => name)).toEqual(['app', 'conf.d'])
  expect(folders.get('/srv/conf.d')?.entries.map(({ name }) => name)).toEqual(['ssl'])
  expect(current).toBe('/srv/conf.d/ssl')
})

test('a file in a folder of root is a text that is not saved yet', async () => {
  const { naming, service, files, tab } = await openNaming()
  service.put('/srv/app/', '', { lockedBy: 'root' })
  naming.ask({ kind: 'file', folder: '/srv/app', path: '' })
  await naming.answer('b.conf')
  const file = files.shownIn(tab().tabId)
  expect([naming.question.value, naming.failure.value]).toEqual([null, null])
  expect([file?.path, file?.isChanged]).toEqual(['/srv/app/b.conf', true])
  expect(file?.creation).toEqual({ folder: '/srv/app', owner: 'root' })
  expect(service.textOf('/srv/app/b.conf')).toBeUndefined()
})
