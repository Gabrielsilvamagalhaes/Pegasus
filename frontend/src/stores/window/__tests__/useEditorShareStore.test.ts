import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeEditorShareStorage } from '../../../services/window/__tests__/FakeEditorShareStorage'
import { editorShares, useEditorShareStore } from '../useEditorShareStore'

beforeEach(() => setActivePinia(createPinia()))

test('leaves room for the terminal and for the editor', () => {
  const split = useEditorShareStore()
  split.resize(99)
  expect(split.share).toBe(editorShares.most)
  split.resize(-5)
  expect(split.share).toBe(editorShares.least)
})

test('remembers a whole number of percent when told to', () => {
  const storage = new FakeEditorShareStorage()
  const split = useEditorShareStore()
  split.load(storage)
  expect(split.share).toBe(editorShares.usual)
  split.resize(41.7)
  expect(storage.saved).toBeNull()
  split.keep(storage)
  expect(storage.saved).toBe(42)
  split.resize(70)
  split.load(storage)
  expect(split.share).toBe(42)
})
