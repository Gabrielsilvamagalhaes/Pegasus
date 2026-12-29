import { expect, test } from 'vitest'
import { createLocalEditorShareStorage } from '../editorShareStorage'

test('keeps the share between runs', () => {
  window.localStorage.clear()
  const storage = createLocalEditorShareStorage(window.localStorage)
  expect(storage.load()).toBeNull()
  storage.save(45)
  expect(createLocalEditorShareStorage(window.localStorage).load()).toBe(45)
})
