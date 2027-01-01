import { expect, test } from 'vitest'
import type { FileEntry } from '../../../types/files/files'
import type { FolderTree, NewEntry, TreeFolder } from '../../../types/files/folderTree'
import { treeRows } from '../treeRows'

function folder(entries: FileEntry[], changes: Partial<TreeFolder> = {}): TreeFolder {
  const read = { isCut: false, unlisted: 0, isReading: false, failure: null, isRoots: false }
  return { entries, ...read, ...changes }
}

function entry(name: string, kind: FileEntry['kind'] = 'file'): FileEntry {
  return { name, kind, isLink: false, isClosed: false, size: 1 }
}

function tree(folders: Record<string, TreeFolder>, ...unfolded: string[]): FolderTree {
  return {
    sessionId: 'a',
    root: '/srv',
    folders: new Map(Object.entries(folders)),
    unfolded: new Set(unfolded),
    current: '',
  }
}

const briefly = (read: FolderTree, newEntry: NewEntry | null = null) =>
  treeRows(read, newEntry).map((row) => {
    if (row.kind === 'new') return `${row.level} new ${row.entry.kind}`
    return `${row.level} ${row.kind === 'entry' ? row.path : row.note}`
  })

test('a folder that is closed to the user has a line with the way in', () => {
  const closed = { code: 'files.no_permission', detail: '', params: {} }
  const read = tree({ '/srv': folder([], { failure: closed }) })
  expect(briefly(read)).toEqual(['1 closed', '1 unlock'])
})

test('lists what is unfolded under its folder, and nothing of the rest', () => {
  const folders = {
    '/srv': folder([entry('app', 'folder'), entry('old', 'folder'), entry('a.txt')]),
    '/srv/app': folder([entry('b.txt')]),
    '/srv/old': folder([entry('c.txt')]),
  }
  const read = tree(folders, '/srv/app')
  expect(briefly(read)).toEqual(['1 /srv/app', '2 /srv/app/b.txt', '1 /srv/old', '1 /srv/a.txt'])
  expect(treeRows(read)[2]).toMatchObject({ position: 2, count: 3, isUnfolded: false })
})

test('says what there is to say about a folder', () => {
  const failure = { code: 'files.no_answer', detail: '', params: {} }
  const folders = {
    '/srv': folder([entry('a', 'folder'), entry('b', 'folder'), entry('c', 'folder')], {
      isCut: true,
      unlisted: 2,
    }),
    '/srv/a': folder([]),
    '/srv/b': folder([], { isReading: true }),
    '/srv/c': folder([], { failure }),
  }
  expect(briefly(tree(folders, '/srv/a', '/srv/b', '/srv/c'))).toEqual([
    '1 /srv/a',
    '2 empty',
    '1 /srv/b',
    '2 reading',
    '1 /srv/c',
    '2 failed',
    '1 cut',
    '1 unlisted',
  ])
})

test('keeps the old lines while a folder is read again, and has none before the first', () => {
  const read = tree({ '/srv': folder([entry('a')], { isReading: true }) })
  expect(briefly(read)).toEqual(['1 /srv/a'])
  expect(treeRows({ ...read, root: '' })).toEqual([])
})

test('asks for the name of a new entry on the first line of its folder', () => {
  const folders = { '/srv': folder([entry('app', 'folder')]), '/srv/app': folder([entry('b')]) }
  const read = tree(folders, '/srv/app')
  expect(briefly(read, { kind: 'file', folder: '/srv/app' })).toEqual([
    '1 /srv/app',
    '2 new file',
    '2 /srv/app/b',
  ])
  expect(briefly(read, { kind: 'folder', folder: '/srv' })[0]).toBe('1 new folder')
})
