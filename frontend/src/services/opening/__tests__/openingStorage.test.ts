import { expect, test } from 'vitest'
import { createLocalOpeningStorage } from '../openingStorage'
import { FakeWebStorage } from './FakeOpening'

test('the animation is on until it is turned off', () => {
  const storage = createLocalOpeningStorage(new FakeWebStorage())
  expect(storage.load()).toBe(true)
  storage.save(false)
  expect(storage.load()).toBe(false)
  storage.save(true)
  expect(storage.load()).toBe(true)
})
