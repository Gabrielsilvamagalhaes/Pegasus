import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { treeRows } from '../../../services/files/treeRows'
import { useOpenFilesStore } from '../../../stores/files/useOpenFilesStore'
import type { EntryRow } from '../../../types/files/folderTree'
import { useEntryDeletion } from '../useEntryDeletion'
import { withFiles } from './withSetup'

async function openDeletion() {
  const reach = withFiles({ '/srv/app/a.conf': 'x', '/srv/b.conf': 'y' }, useEntryDeletion)
  await reach.reader.openRoot('')
  const rows = () => treeRows(reach.reader.tree.value).map((row) => row.key)
  const ask = (path: string) => {
    const row = treeRows(reach.reader.tree.value).find(({ key }) => key === path)
    reach.tested.ask(row as EntryRow)
  }
  return { ...reach, deletion: reach.tested, rows, ask }
}

test('deletes a file, and closes it in the editor', async () => {
  const { deletion, ask, rows, texts, tab } = await openDeletion()
  await texts.open(tab().tabId, '/srv/b.conf')
  ask('/srv/b.conf')
  await deletion.confirm(false)
  expect([deletion.row.value, rows()]).toEqual([null, ['/srv/app']])
  expect(useOpenFilesStore().filesOf(tab().tabId)).toEqual([])
})

test('the content of a folder needs a second yes', async () => {
  const { deletion, ask, service } = await openDeletion()
  ask('/srv/app')
  await deletion.confirm(false)
  expect([deletion.isNotEmpty.value, deletion.row.value?.path]).toEqual([true, '/srv/app'])
  expect(service.textOf('/srv/app/a.conf')).toBe('x')
  await deletion.confirm(true)
  expect(service.textOf('/srv/app/a.conf')).toBeUndefined()
  ask('/srv/b.conf')
  expect(deletion.isNotEmpty.value).toBe(false)
})

test('says why something was not deleted, and shows what is left', async () => {
  const { deletion, ask, service, rows } = await openDeletion()
  service.failures.deleteEntry = filesError('partly_deleted', { count: '1' })
  ask('/srv/app')
  service.put('/srv/new')
  await deletion.confirm(true)
  expect([deletion.failure.value?.code, deletion.isBusy.value]).toEqual([
    'files.partly_deleted',
    false,
  ])
  expect(rows()).toContain('/srv/new')
})

test('dismissing the question stops a deletion, which does not close the next one', async () => {
  const { deletion, ask, service } = await openDeletion()
  let stopped = false
  let settle = () => {}
  service.deleteEntry = (_id, _path, _withContent, signal) =>
    new Promise<void>((_, reject) => {
      signal.addEventListener('abort', () => {
        stopped = true
      })
      settle = () => reject(filesError('partly_deleted'))
    })
  ask('/srv/app')
  const deleting = deletion.confirm(true)
  expect(deletion.isBusy.value).toBe(true)
  deletion.dismiss()
  ask('/srv/b.conf')
  settle()
  await deleting
  expect(stopped).toBe(true)
  expect([deletion.row.value?.path, deletion.failure.value]).toEqual(['/srv/b.conf', null])
})
