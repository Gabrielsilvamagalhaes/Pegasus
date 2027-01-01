import { expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { treeRows } from '../../../services/files/treeRows'
import type { FolderListing } from '../../../types/files/files'
import { withFiles } from './withSetup'

const contents = {
  '/srv/app/config/a.conf': '',
  '/srv/app/run.sh': '',
  '/srv/b10': '',
  '/srv/b9': '',
}

async function openTree() {
  const reach = withFiles(contents, () => null)
  await reach.reader.openRoot('')
  const rows = () =>
    treeRows(reach.reader.tree.value).map((row) =>
      row.kind === 'entry' ? row.path : 'note' in row ? row.note : row.key,
    )
  return { ...reach, rows }
}

test('starts at the home folder and reads a folder when it is unfolded', async () => {
  const { reader, service, rows } = await openTree()
  expect(reader.tree.value.root).toBe('/srv')
  expect(rows()).toEqual(['/srv/app', '/srv/b9', '/srv/b10'])
  await reader.toggle('/srv/app')
  expect(rows()).toEqual(['/srv/app', '/srv/app/config', '/srv/app/run.sh', '/srv/b9', '/srv/b10'])
  expect(service.calls).toEqual(['listFolder a ', 'listFolder a /srv/app'])
})

test('folding takes the current entry along', async () => {
  const { reader, rows } = await openTree()
  await reader.unfold('/srv/app')
  reader.tree.value.current = '/srv/app/run.sh'
  await reader.toggle('/srv/app')
  expect(rows()).toHaveLength(3)
  expect(reader.tree.value.current).toBe('/srv/app')
})

test('a root that cannot be read leaves the tree as it is', async () => {
  const { reader } = await openTree()
  expect((await reader.openRoot('/nowhere'))?.code).toBe('files.not_found')
  expect(reader.tree.value.root).toBe('/srv')
})

test('a folder that cannot be read says so in its place, until it can', async () => {
  const { reader, service, rows } = await openTree()
  service.failures.listFolder = filesError('no_answer')
  await reader.unfold('/srv/app')
  expect(rows().slice(0, 2)).toEqual(['/srv/app', 'failed'])
  service.failures = {}
  await reader.refresh()
  expect(rows()[1]).toBe('/srv/app/config')
})

test('refreshing reads what is on screen alone', async () => {
  const { reader, service, rows } = await openTree()
  await reader.unfold('/srv/app')
  await reader.unfold('/srv/app/config')
  reader.fold('/srv/app')
  service.calls = []
  service.put('/srv/new')
  await reader.refresh()
  expect(service.calls).toEqual(['listFolder a /srv'])
  expect(rows()).toContain('/srv/new')
  await reader.refreshFolder('/srv/other')
  expect(service.calls).toHaveLength(1)
})

test('reveals a folder under the root, and makes any other one the root', async () => {
  const { reader, rows } = await openTree()
  await reader.reveal('/srv/app/config')
  expect(rows()).toContain('/srv/app/config/a.conf')
  expect(reader.tree.value.current).toBe('/srv/app/config')
  await reader.reveal('/')
  expect(reader.tree.value.root).toBe('/')
})

test('forgets what is under a path that is gone', async () => {
  const { reader } = await openTree()
  await reader.reveal('/srv/app/config')
  reader.forget('/srv/app')
  const { folders, unfolded, current } = reader.tree.value
  expect([[...folders.keys()], unfolded.size, current]).toEqual([['/srv'], 0, ''])
})

test('of two readings of a folder the last one counts', async () => {
  const { reader, service, rows } = await openTree()
  const answers: ((listing: FolderListing) => void)[] = []
  service.listFolder = () => new Promise((resolve) => answers.push(resolve))
  const readings = [reader.refreshFolder('/srv'), reader.refreshFolder('/srv')]
  const listing = (name: string): FolderListing => ({
    ...{ path: '/srv', isCut: false, unlisted: 0 },
    entries: [{ name, kind: 'file', isLink: false, isClosed: false, size: 0 }],
  })
  answers[1]?.(listing('new'))
  answers[0]?.(listing('old'))
  await Promise.all(readings)
  expect(rows()).toEqual(['/srv/new'])
})

test('a folder that sudo opened stays as it was when sudo wants a password again', async () => {
  const { reader, service, rows } = await openTree()
  service.put('/srv/app/', '', { isClosed: true, lockedBy: 'root' })
  await reader.unfold('/srv/app')
  expect(rows()).toEqual(['/srv/app', 'closed', 'unlock', '/srv/b9', '/srv/b10'])
  service.sudoPassword = 'right'
  await expect(reader.unfoldAsRoot('/srv/app', 'wrong')).rejects.toThrow('sudo_refused')
  await reader.unfoldAsRoot('/srv/app', 'right')
  const open = ['/srv/app', '/srv/app/config', '/srv/app/run.sh', '/srv/b9', '/srv/b10']
  expect(rows()).toEqual(open)
  await reader.refresh()
  expect(rows()).toEqual(open)
  service.sudoPassword = ''
  service.remove('/srv/app/run.sh')
  await reader.refresh()
  expect(rows()).toEqual(['/srv/app', '/srv/app/config', '/srv/b9', '/srv/b10'])
})
