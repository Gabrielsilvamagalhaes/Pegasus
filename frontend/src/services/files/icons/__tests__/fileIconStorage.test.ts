import { beforeEach, expect, test } from 'vitest'
import { createLocalFileIconStorage } from '../fileIconStorage'

beforeEach(() => localStorage.clear())

test('keeps the choice', () => {
  createLocalFileIconStorage(localStorage).save('simple')
  expect(createLocalFileIconStorage(localStorage).load()).toBe('simple')
})

test.each([null, 'seti'])('has the icons in color when %s is saved', (saved) => {
  if (saved) localStorage.setItem('pegasus.files.icons', saved)
  expect(createLocalFileIconStorage(localStorage).load()).toBe('material')
})
