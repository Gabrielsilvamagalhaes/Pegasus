import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope } from 'vue'
import { FakeDictationService } from '../../../services/dictation/__tests__/FakeDictationService'
import { useDictation } from '../useDictation'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

function startScope(service: FakeDictationService | null = new FakeDictationService()) {
  const scope = effectScope()
  const texts: string[] = []
  const dictation = scope.run(() =>
    useDictation(service, {
      language: () => 'pt',
      longestSeconds: () => 3,
      onText: (text) => texts.push(text),
    }),
  )
  if (!dictation) throw new Error('no scope')
  return { scope, texts, ...dictation }
}

test('goes from the microphone to the text', async () => {
  const service = new FakeDictationService()
  const { step, seconds, level, texts, start, finish } = startScope(service)
  const starting = start()
  expect(step.value).toBe('starting')
  await starting
  service.hear(0.6)
  vi.advanceTimersByTime(2000)
  expect([step.value, seconds.value, level.value]).toEqual(['listening', 2, 0.6])
  const finishing = finish()
  expect([step.value, level.value]).toEqual(['writing', 0])
  await finishing
  expect([step.value, texts]).toEqual(['idle', ['git pull']])
  expect(service.calls).toEqual(['start', 'finish pt'])
})

test('finishes by itself after the longest time', async () => {
  const service = new FakeDictationService()
  const { start, texts } = startScope(service)
  await start()
  vi.advanceTimersByTime(10_000)
  await flushPromises()
  expect(texts).toEqual(['git pull'])
  expect(service.calls).toEqual(['start', 'finish pt'])
})

test('says why it failed, and starts again', async () => {
  const service = new FakeDictationService()
  service.failures.start = new Error('', {
    cause: { code: 'dictation.no_microphone', detail: 'silent' },
  })
  const { step, failure, start } = startScope(service)
  await start()
  expect([step.value, failure.value?.code]).toEqual(['failed', 'dictation.no_microphone'])
  service.failures = {}
  await start()
  expect(step.value).toBe('listening')
})

test('drops the text of a dictation that was canceled', async () => {
  const service = new FakeDictationService()
  const { step, texts, start, finish, cancel } = startScope(service)
  await start()
  let release = () => {}
  service.hold = new Promise((resolve) => {
    release = resolve
  })
  const finishing = finish()
  cancel()
  release()
  await finishing
  expect([step.value, texts]).toEqual(['idle', []])
  expect(service.calls).toEqual(['start', 'finish pt', 'cancel'])
})

test('turns off a microphone that starts after the cancel', async () => {
  const service = new FakeDictationService()
  let release = () => {}
  service.hold = new Promise((resolve) => {
    release = resolve
  })
  const { step, start, cancel } = startScope(service)
  const starting = start()
  cancel()
  release()
  await starting
  expect(step.value).toBe('idle')
  expect(service.calls).toEqual(['start', 'cancel', 'cancel'])
})

test('turns the microphone off with its scope', async () => {
  const service = new FakeDictationService()
  const { scope, start } = startScope(service)
  await start()
  scope.stop()
  vi.advanceTimersByTime(10_000)
  expect(service.calls).toEqual(['start', 'cancel'])
  expect(service.listening).toBe(0)
})

test('does nothing without a backend', async () => {
  const { step, start } = startScope(null)
  await start()
  expect(step.value).toBe('idle')
})
