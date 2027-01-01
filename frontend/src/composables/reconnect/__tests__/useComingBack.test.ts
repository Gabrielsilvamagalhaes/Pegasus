import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useLostTabStore } from '../../../stores/reconnect/useLostTabStore'
import { useReconnectStore } from '../../../stores/reconnect/useReconnectStore'
import type { LostTabPhase } from '../../../types/reconnect/lostTab'
import type { SessionTab } from '../../../types/tabs/tab'
import { useComingBack } from '../useComingBack'

beforeEach(() => setActivePinia(createPinia()))

const ended: SessionTab = {
  tabId: 't',
  sessionId: 'old',
  hostId: 'a',
  label: 'web-1',
  address: '10.0.0.1',
  port: 22,
  user: 'root',
  opener: 'user',
  endReason: 'connection_lost',
}

function lose(phase: LostTabPhase): void {
  useLostTabStore().lost.t = {
    tabId: 't',
    sessionId: 'old',
    lostAt: 0,
    phase,
    failure: null,
    secretKind: 'password',
    isSending: false,
  }
}

test.each([
  ['trying', true],
  ['password', true],
  ['stopped', false],
  ['silent', false],
] as const)('a lost tab that is %s comes back: %s', (phase, expected) => {
  lose(phase)
  expect(useComingBack(() => ended).value).toBe(expected)
})

test('so does one that the user reconnects, but not one that is open or that ended', () => {
  expect(useComingBack(() => null).value).toBe(false)
  expect(useComingBack(() => ({ ...ended, endReason: null })).value).toBe(false)
  const comesBack = useComingBack(() => ended)
  expect(comesBack.value).toBe(false)
  useReconnectStore().start('t')
  expect(comesBack.value).toBe(true)
})
