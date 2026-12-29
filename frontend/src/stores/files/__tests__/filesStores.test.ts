import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { fileCopy } from '../../../services/files/__tests__/FakeFilesService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useFileCopiesStore } from '../useFileCopiesStore'
import { useFolderTreeStore } from '../useFolderTreeStore'
import { useOpenFilesStore } from '../useOpenFilesStore'

beforeEach(() => setActivePinia(createPinia()))

test('a file is open once in a tab, and once more in another', () => {
  const open = useOpenFilesStore()
  const first = open.add('t1', '/a')
  open.add('t1', '/b')
  expect(open.add('t1', '/a')).toBe(first)
  open.add('t2', '/a')
  expect(open.filesOf('t1').map((file) => file.path)).toEqual(['/a', '/b'])
  expect([open.shownIn('t1')?.path, open.filesOf('t2').length]).toEqual(['/a', 1])
  expect(open.shownIn('t3')).toBeNull()
})

test('the file next to a closed one takes its place', () => {
  const open = useOpenFilesStore()
  const [a, b, c] = ['/a', '/b', '/c'].map((path) => open.add('t', path))
  if (!a || !b || !c) throw new Error('expected three files')
  open.show(b)
  open.close(b)
  expect(open.shownIn('t')).toBe(c)
  open.close(a)
  expect(open.shownIn('t')).toBe(c)
  open.close(c)
  expect(open.shownIn('t')).toBeNull()
})

test('files follow what is renamed, and close with what is deleted unless not saved', () => {
  const open = useOpenFilesStore()
  const kept = open.add('t', '/app/kept')
  open.add('t', '/app/lost')
  open.add('t', '/apple')
  kept.isChanged = true
  open.move('t', '/app', '/web')
  expect(open.filesOf('t').map((file) => file.path)).toEqual(['/web/kept', '/web/lost', '/apple'])
  open.closeDeleted('t', '/web')
  expect(open.filesOf('t').map((file) => file.path)).toEqual(['/web/kept', '/apple'])
  expect(open.unsavedIn('t')).toEqual([kept])
})

test('files and trees go with their tabs', () => {
  const open = useOpenFilesStore()
  const trees = useFolderTreeStore()
  open.add('t1', '/a')
  open.add('t2', '/a')
  const tree = trees.treeOf({ ...liveSession('a'), tabId: 't1', endReason: null })
  tree.root = '/srv'
  open.keepTabs(['t1'])
  trees.keepTabs(['t1'])
  expect(open.files.map((file) => file.tabId)).toEqual(['t1'])
  expect(trees.trees.t1?.root).toBe('/srv')
  trees.keepTabs([])
  expect(trees.trees).toEqual({})
})

test('a copy that starts takes away those that are done, and no failure', () => {
  const copies = useFileCopiesStore()
  copies.note(fileCopy({ id: '1' }))
  copies.note(fileCopy({ id: '2', state: 'failed' }))
  copies.note(fileCopy({ id: '1', state: 'done' }))
  expect(copies.copiesOf('a').map(({ id, state }) => id + state)).toEqual(['1done', '2failed'])
  copies.note(fileCopy({ id: '3' }))
  expect(copies.copiesOf('a').map(({ id }) => id)).toEqual(['2', '3'])
  copies.dismiss('2')
  expect(copies.copiesOf('a').map(({ id }) => id)).toEqual(['3'])
  expect(copies.copiesOf('b')).toEqual([])
})
