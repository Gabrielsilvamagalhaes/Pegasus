import { expect, test } from 'vitest'
import type { OpenFile } from '../../../types/files/openFile'
import { troubleKindOf } from '../fileTrouble'
import { FakeEditorBuffer } from './FakeEditorKit'

function troubled(code: string, changes: Partial<OpenFile> = {}, version = 'v2'): OpenFile {
  return {
    id: 'f',
    tabId: 't',
    path: '/a',
    buffer: new FakeEditorBuffer('/a', ''),
    version: 'v1',
    isChanged: true,
    isBusy: false,
    trouble: { code: `files.${code}`, detail: '', params: { version } },
    ...changes,
  }
}

test.each([
  ['changed', {}, 'v2', 'changed'],
  ['changed', {}, 'none', 'deleted'],
  ['not_writable', {}, 'v2', 'notWritable'],
  ['connection_lost', {}, 'v2', 'notSaved'],
  ['not_found', { isChanged: false }, 'v2', 'notRead'],
  ['not_text', { buffer: null }, 'v2', 'notText'],
  ['too_large', { buffer: null }, 'v2', 'tooLarge'],
  ['no_permission', { buffer: null }, 'v2', 'notOpened'],
])('sorts %s with %o', (code, changes, version, kind) => {
  expect(troubleKindOf(troubled(code, changes, version))).toBe(kind)
})

test('a file without trouble has no kind', () => {
  expect(troubleKindOf(troubled('changed', { trouble: null }))).toBeNull()
})
