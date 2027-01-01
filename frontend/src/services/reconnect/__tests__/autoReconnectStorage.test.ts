import { beforeEach, expect, test } from 'vitest'
import { createLocalAutoReconnectStorage } from '../autoReconnectStorage'

beforeEach(() => window.localStorage.clear())

test('is on until the user turns it off, and remembers that', () => {
  const storage = createLocalAutoReconnectStorage(window.localStorage)
  expect(storage.load()).toBe(true)
  storage.save(false)
  expect(createLocalAutoReconnectStorage(window.localStorage).load()).toBe(false)
  storage.save(true)
  expect(storage.load()).toBe(true)
})

test('is on when what was kept cannot be read', () => {
  window.localStorage.setItem('pegasus.reconnect', '{broken')
  expect(createLocalAutoReconnectStorage(window.localStorage).load()).toBe(true)
})
