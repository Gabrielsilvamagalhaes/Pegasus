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

test.each([true, false])('a question takes the focus only from no field (%s)', (typing) => {
  const field = document.body.appendChild(document.createElement('textarea'))
  if (typing) field.focus()
  const service = new FakeCredentialService()
  const { store } = listening(service)
  service.ask()
  expect(store.current?.takesFocus).toBe(!typing)
  field.remove()
})

test('stops listening with its scope', () => {
  const service = new FakeCredentialService()
  const { scope, store } = listening(service)
  scope.stop()
  service.ask()
  expect(store.current).toBeNull()
})
