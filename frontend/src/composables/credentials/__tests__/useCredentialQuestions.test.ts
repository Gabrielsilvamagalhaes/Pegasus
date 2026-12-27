import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeCredentialService,
  questionFixture,
} from '../../../services/credentials/__tests__/FakeCredentialService'
import { useCredentialStore } from '../../../stores/credentials/useCredentialStore'
import { useCredentialQuestions } from '../useCredentialQuestions'

beforeEach(() => setActivePinia(createPinia()))

function listening(service: FakeCredentialService) {
  const scope = effectScope()
  scope.run(() => useCredentialQuestions(service))
  return { scope, store: useCredentialStore() }
}

test('shows what was already waiting, once, and not what settled meanwhile', async () => {
  const service = new FakeCredentialService()
  service.waiting = [questionFixture(), questionFixture({ questionId: 'q2' })]
  const { store } = listening(service)
  service.ask()
  service.settle('q2')
  await flushPromises()
  expect(store.questions.map((question) => question.questionId)).toEqual(['q1'])
})

test('stops listening with its scope', () => {
  const service = new FakeCredentialService()
  const { scope, store } = listening(service)
  scope.stop()
  service.ask()
  expect(store.current).toBeNull()
})
