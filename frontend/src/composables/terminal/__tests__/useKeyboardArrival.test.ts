import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope, nextTick } from 'vue'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { useKeyboardArrival } from '../useKeyboardArrival'

const entry = { id: 'q1', name: 'web' }

beforeEach(() => setActivePinia(createPinia()))

function arriveInScope() {
  const scope = effectScope()
  let focused = 0
  const arrive = scope.run(() => useKeyboardArrival(() => focused++))
  arrive?.()
  return { scope, focused: () => focused }
}

test('takes the keyboard at once when no secret is asked for', () => {
  expect(arriveInScope().focused()).toBe(1)
})

test('takes it once the last dialog was answered', async () => {
  const entries = useSecretEntryStore()
  entries.open(entry, 'tab')
  entries.open({ id: 'q2', name: 'db' }, 'tab')
  const { focused } = arriveInScope()
  entries.close('q1')
  await nextTick()
  expect(focused()).toBe(0)
  entries.close('q2')
  await nextTick()
  expect(focused()).toBe(1)
})

test('never takes it after a dialog that left without an answer', async () => {
  const entries = useSecretEntryStore()
  entries.open(entry, 'tab')
  const { focused } = arriveInScope()
  entries.interrupt(entry)
  await nextTick()
  entries.acknowledge()
  await nextTick()
  expect(focused()).toBe(0)
})

test('takes nothing once the terminal is gone', async () => {
  const entries = useSecretEntryStore()
  entries.open(entry, 'tab')
  const { scope, focused } = arriveInScope()
  scope.stop()
  entries.close(entry.id)
  await nextTick()
  expect(focused()).toBe(0)
})
