import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, ref } from 'vue'
import { FakeDictationService } from '../../../services/dictation/__tests__/FakeDictationService'
import type { DictationStep } from '../useDictation'
import { useSpokenSoFar } from '../useSpokenSoFar'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

function startScope(isFast = true) {
  const service = new FakeDictationService()
  const step = ref<DictationStep>('idle')
  const scope = effectScope()
  const spoken = scope.run(() =>
    useSpokenSoFar(service, { step, language: () => 'pt', isFast: () => isFast }),
  )
  if (!spoken) throw new Error('no scope')
  const hearMore = async (text: string) => {
    service.heardSoFar = text
    await vi.advanceTimersByTimeAsync(1000)
  }
  return { service, step, scope, spoken, hearMore }
}

test('follows the user, keeps the text while the final one is written, then forgets it', async () => {
  const { service, step, spoken, hearMore } = startScope()
  await hearMore('nothing yet')
  expect(spoken.value).toBe('')
  step.value = 'listening'
  await hearMore('git')
  expect([spoken.value, service.draftLanguage]).toEqual(['git', 'pt'])
  await hearMore('git pull')
  expect(spoken.value).toBe('git pull')
  step.value = 'writing'
  await hearMore('too late')
  expect(spoken.value).toBe('git pull')
  step.value = 'idle'
  expect(spoken.value).toBe('')
})

test('asks for nothing where the computer is too slow', async () => {
  const { service, step, spoken, hearMore } = startScope(false)
  step.value = 'listening'
  await hearMore('git')
  expect([spoken.value, service.draftLanguage]).toEqual(['', ''])
})

test('stops asking after a failure, and with its scope', async () => {
  const { service, step, scope, spoken, hearMore } = startScope()
  service.failures.soFar = new Error('no memory')
  step.value = 'listening'
  await hearMore('git')
  service.failures = {}
  await hearMore('git')
  expect(spoken.value).toBe('')
  step.value = 'idle'
  step.value = 'listening'
  await hearMore('git')
  scope.stop()
  await hearMore('git pull')
  expect(spoken.value).toBe('git')
  expect(vi.getTimerCount()).toBe(0)
})
