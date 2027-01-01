import { expect, test } from 'vitest'
import type { FileEntry } from '../../../types/files/files'
import { inReadingOrder } from '../entryOrder'
import { childPath, folderOf, isWithin, movedPath, nameOf, partsOf } from '../filePath'
import { longSize, shortSize } from '../fileSize'
import { isShownWhole, shownText } from '../shownText'

test('takes paths apart and puts them together', () => {
  expect([childPath('/', 'etc'), childPath('/etc', 'hosts')]).toEqual(['/etc', '/etc/hosts'])
  expect([folderOf('/etc/hosts'), folderOf('/etc'), folderOf('/')]).toEqual(['/etc', '/', '/'])
  expect([nameOf('/etc/hosts'), nameOf('/')]).toEqual(['hosts', '/'])
  expect(partsOf('/').map((part) => part.path)).toEqual(['/'])
  expect(partsOf('/srv/a b')).toEqual([
    { name: '/', path: '/' },
    { name: 'srv', path: '/srv' },
    { name: 'a b', path: '/srv/a b' },
  ])
})

test('a folder does not hold what only starts like it', () => {
  expect([isWithin('/srv/a', '/srv'), isWithin('/srv', '/srv'), isWithin('/x', '/')]).toEqual([
    true,
    true,
    true,
  ])
  expect(isWithin('/srv2', '/srv')).toBe(false)
  expect(movedPath('/a/b/c', '/a/b', '/a/x')).toBe('/a/x/c')
  expect(movedPath('/a/bc', '/a/b', '/a/x')).toBe('/a/bc')
})

test.each([
  [0, '0', '0 bytes'],
  [412, '412', '412 bytes'],
  [1024, '1.0K', '1.0 KB'],
  [1_503_238_553, '1.4G', '1.4 GB'],
  [5 * 1024 ** 5, '5120.0T', '5120.0 TB'],
])('says %d bytes briefly and in full', (bytes, short, long) => {
  expect([shortSize(bytes), longSize(bytes)]).toEqual([short, long])
})

test.each([
  ['line\nend', 'line\uFFFDend'],
  ['invoice\u202Efdp.exe', 'invoice\uFFFDfdp.exe'],
  ['zero\u200Bwidth', 'zero\uFFFDwidth'],
  ['wide\u3000space', 'wide\uFFFDspace'],
  ['\x1b[31m', '\uFFFD[31m'],
  ['blank\u2800', 'blank\uFFFD'],
])('shows %j without what cannot be seen', (raw, shown) => {
  expect(shownText(raw)).toBe(shown)
  expect(isShownWhole(raw)).toBe(false)
})

test('leaves a common name as it is, in any language', () => {
  for (const name of ['a b.txt', 'relatório.md', '日本語', '.env']) {
    expect([shownText(name), isShownWhole(name)]).toEqual([name, true])
  }
  // It stands for something else, so it is no name to go by.
  expect(isShownWhole('a\uFFFD')).toBe(false)
})

test('sorts folders first and numbers by their value', () => {
  const entry = (name: string, kind: FileEntry['kind'] = 'file') => ({
    name,
    kind,
    isLink: false,
    isClosed: false,
    size: 0,
  })
  const names = ['a10', 'B', 'a2', 'A2', '.env', 'socket'].map((name) => entry(name))
  const sorted = inReadingOrder([...names, entry('z', 'folder')])
  expect(sorted.map(({ name }) => name)).toEqual(['z', '.env', 'A2', 'a2', 'a10', 'B', 'socket'])
})
