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
