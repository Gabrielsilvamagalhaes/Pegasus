import { expect, test } from 'vitest'
import type { TreeFolder } from '../../../types/files/folderTree'
import { checkNewName } from '../newEntryName'

function folder(names: string[], changes: Partial<TreeFolder> = {}): TreeFolder {
  const file = { kind: 'file' as const, isLink: false, isClosed: false, size: 0 }
  const entries = names.map((name) => ({ name, ...file }))
  const read = { isCut: false, unlisted: 0, isReading: false, failure: null, isRoots: false }
  return { entries, ...read, ...changes }
}

const folders = new Map([
  ['/srv', folder(['app', 'a.conf'])],
  ['/srv/app', folder(['b.conf'])],
])

test.each([
  ['c.conf', 'fits', []],
  ['a.conf', 'taken', []],
  ['app', 'taken', []],
  ['app/b.conf', 'taken', []],
  ['app/c.conf', 'fits', []],
  ['new/a.conf', 'fits', ['new']],
  ['app/x/y/z', 'fits', ['x', 'y']],
  ['', 'incomplete', []],
  ['new/', 'incomplete', []],
  ['/new', 'invalid', []],
  ['a//b', 'invalid', []],
  ['..', 'invalid', []],
  ['../b', 'invalid', []],
  ['é'.repeat(128), 'invalid', []],
])('%s: %s', (name, state, missing) => {
  expect(checkNewName(folders, '/srv', name)).toEqual({ state, missing })
})

test('claims nothing about a folder that was not read whole', () => {
  const partly = new Map([['/srv', folder(['a'], { isCut: true })]])
  expect(checkNewName(partly, '/srv', 'b/c')).toEqual({ state: 'fits', missing: [] })
  expect(checkNewName(partly, '/srv', 'a').state).toBe('taken')
  expect(checkNewName(partly, '/srv/a', 'c').state).toBe('fits')
})
