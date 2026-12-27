import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useSecretEntryStore } from '../useSecretEntryStore'

const first = { id: 'q1', name: 'db-1' }
const second = { id: 'q2', name: 'web-1' }

beforeEach(() => setActivePinia(createPinia()))

test('the keyboard is held until every dialog is closed', () => {
  const entries = useSecretEntryStore()
  entries.open(first, 'window')
  entries.open(second, 'tab')
  entries.close('q1')
  expect(entries.held).toMatchObject(second)
  expect(entries.covers).toBe(false)
  entries.close('q2')
  expect(entries.held).toBeNull()
})

test('an interrupted dialog holds it until acknowledged, under its own name', () => {
  const entries = useSecretEntryStore()
  entries.open(first, 'window')
  entries.interrupt(first)
  entries.interrupt(second)
  expect(entries.held).toEqual(first)
  expect(entries.covers).toBe(true)
  entries.acknowledge()
  expect(entries.held).toBeNull()
})
