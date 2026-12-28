import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useSessionDirectoryStore } from '../useSessionDirectoryStore'

beforeEach(() => setActivePinia(createPinia()))

test('keeps the last directory of each session until it is forgotten', () => {
  const directories = useSessionDirectoryStore()
  expect(directories.directoryOf('one')).toBe('')
  directories.note('one', '/srv')
  directories.note('two', '/etc')
  directories.note('one', '/srv/app')
  expect(directories.directoryOf('one')).toBe('/srv/app')
  directories.forget('one')
  expect([directories.directoryOf('one'), directories.directoryOf('two')]).toEqual(['', '/etc'])
})
