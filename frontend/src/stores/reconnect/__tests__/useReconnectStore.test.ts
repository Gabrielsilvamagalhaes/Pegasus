import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useReconnectStore } from '../useReconnectStore'

describe('useReconnectStore', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('allows one attempt per tab at a time', () => {
    const store = useReconnectStore()
    expect(store.start('tab-1')).toBe(true)
    expect(store.start('tab-1')).toBe(false)
    expect(store.start('tab-2')).toBe(true)
  })

  it('keeps why an attempt failed until the next one', () => {
    const store = useReconnectStore()
    const failure = { code: 'terminal.unreachable', detail: '', params: {} }
    store.start('tab-1')
    store.fail('tab-1', failure)
    expect(store.attempts.get('tab-1')).toEqual({ connecting: false, failure })
    expect(store.start('tab-1')).toBe(true)
    expect(store.attempts.get('tab-1')?.failure).toBeNull()
  })

  it('forgets a finished attempt', () => {
    const store = useReconnectStore()
    store.start('tab-1')
    store.finish('tab-1')
    expect(store.attempts.has('tab-1')).toBe(false)
  })
})
