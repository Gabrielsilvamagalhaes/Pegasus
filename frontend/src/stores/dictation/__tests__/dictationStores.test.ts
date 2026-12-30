import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeDictationPreferencesStorage } from '../../../services/dictation/__tests__/FakeDictationPreferencesStorage'
import {
  FakeDictationService,
  readyModel,
  speechModel,
} from '../../../services/dictation/__tests__/FakeDictationService'
import { useDictationPreferencesStore } from '../useDictationPreferencesStore'
import { useSpeechModelsStore } from '../useSpeechModelsStore'

beforeEach(() => setActivePinia(createPinia()))

test('keeps the choices where they came from', () => {
  const storage = new FakeDictationPreferencesStorage()
  const store = useDictationPreferencesStore()
  store.keepIn(storage)
  store.change({ animation: 'bars' })
  expect(storage.saved).toEqual({ language: 'pt', animation: 'bars' })
  store.keepIn(new FakeDictationPreferencesStorage())
  expect(store.chosen.animation).toBe('bars')
})

test('shares one list of models, which follows the backend', async () => {
  const service = new FakeDictationService([speechModel()])
  const store = useSpeechModelsStore()
  const models = store.modelsOf(service)
  await flushPromises()
  expect(models.inUse.value).toBeNull()
  service.become({ models: [readyModel()] })
  await flushPromises()
  expect(store.modelsOf(service).inUse.value?.id).toBe('turbo')
  expect(service.listening).toBe(1)
})

test('tells why a button did nothing', async () => {
  const service = new FakeDictationService()
  service.failures.remove = new Error('', { cause: { code: 'dictation.unknown', detail: 'busy' } })
  const { failure, remove, use } = useSpeechModelsStore().modelsOf(service)
  await remove('turbo')
  expect(failure.value?.detail).toBe('busy')
  await use('turbo')
  expect(failure.value).toBeNull()
})
