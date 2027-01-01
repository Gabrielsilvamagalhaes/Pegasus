import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useHostAttemptStore } from '../useHostAttemptStore'

beforeEach(() => setActivePinia(createPinia()))

const failure = { code: 'terminal.unreachable', detail: 'timeout', params: {} }

test('an attempt lasts until it is finished, and a new one forgets the failure', () => {
  const store = useHostAttemptStore()
  store.fail('a', failure)
  store.start('a')
  expect([store.isConnecting('a'), store.failureOf('a')]).toEqual([true, null])
  store.fail('a', failure)
  store.finish('a')
  expect([store.isConnecting('a'), store.failureOf('a')]).toEqual([false, failure])
  store.fail('b', failure)
  store.forgetFailure('a')
  expect([store.failureOf('a'), store.failureOf('b')]).toEqual([null, failure])
  store.forgetFailures()
  expect(store.failureOf('b')).toBeNull()
})

test('only the attempt that is cancelled is given up', () => {
  const store = useHostAttemptStore()
  const signals = [store.start('a'), store.start('b')]
  store.cancel('a')
  store.cancel('c')
  expect(signals.map((signal) => signal.aborted)).toEqual([true, false])
})
