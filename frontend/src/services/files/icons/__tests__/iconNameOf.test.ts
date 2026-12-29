import { expect, test } from 'vitest'
import type { FileIconSubject } from '../../../../types/files/fileIcon'
import { type IconRules, iconNameOf } from '../iconNameOf'

const rules: IconRules = {
  file: 'file',
  folder: 'folder',
  fileNames: { dockerfile: 'docker', '.env': 'tune' },
  fileExtensions: { ts: 'typescript', 'spec.ts': 'test-ts', gitignore: 'git' },
  folderNames: { src: 'folder-src', '.idea': 'folder-idea_light' },
}

test.each<[string, FileIconSubject['kind'], boolean, string]>([
  ['server.ts', 'file', false, 'typescript'],
  ['server.spec.ts', 'file', false, 'test-ts'],
  ['a.b.TS', 'file', false, 'typescript'],
  ['Dockerfile', 'file', false, 'docker'],
  ['.env', 'file', false, 'tune'],
  ['.gitignore', 'file', false, 'git'],
  ['notes', 'file', false, 'file'],
  ['notes.', 'file', false, 'file'],
  ['constructor', 'file', false, 'file'],
  ['a.constructor', 'file', false, 'file'],
  ['', 'file', false, 'file'],
  ['a.sock', 'other', false, 'file'],
  ['SRC', 'folder', false, 'folder-src'],
  ['src', 'folder', true, 'folder-src-open'],
  ['.idea', 'folder', true, 'folder-idea-open_light'],
  ['app.ts', 'folder', true, 'folder-open'],
])('%s (%s, unfolded: %s) has the icon %s', (name, kind, isUnfolded, icon) => {
  expect(iconNameOf({ name, kind, isUnfolded }, rules)).toBe(icon)
})
