import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, ref } from 'vue'
import {
  attachQuestion,
  FakeShareService,
} from '../../../services/share/__tests__/FakeShareService'
import { useAttachQuestion } from '../useAttachQuestion'

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

function ask(service: FakeShareService, isShown = ref(true)) {
  const scope = effectScope()
  const asked = scope.run(() => useAttachQuestion(service, 'a', () => isShown.value))
  if (!asked) throw new Error('scope returned nothing; expected the question')
  return { ...asked, isShown, stop: () => scope.stop() }
}

test('the only tab there is needs no choice, and none is chosen among more', async () => {
  const one = ask(new FakeShareService([], attachQuestion(['a'])))
  const more = ask(new FakeShareService([], attachQuestion(['a', 'b'])))
  await flushPromises()
  expect([one.picked.value, more.picked.value]).toEqual(['a', ''])
})

test('what the user picked stays while the question is looked at again', async () => {
  const service = new FakeShareService([], attachQuestion(['a', 'b']))
  const { question, picked, stop } = ask(service)
  await flushPromises()
  picked.value = 'b'
  service.question = attachQuestion(['a'])
  await vi.advanceTimersByTimeAsync(2000)
  expect(question.value?.tabs.map(({ id }) => id)).toEqual(['a'])
  expect(picked.value).toBe('b')
  stop()
  service.question = attachQuestion([])
  await vi.advanceTimersByTimeAsync(9000)
  expect(question.value?.tabs).toHaveLength(1)
})

test('an answer that arrives after a later one changes nothing', async () => {
  const service = new FakeShareService([], attachQuestion(['old']))
  let arrive = () => {}
  service.looking = new Promise((resolve) => {
    arrive = resolve
  })
  const isShown = ref(false)
  const { question, picked } = ask(service, isShown)
  service.looking = Promise.resolve()
  service.question = attachQuestion(['a', 'b'])
  isShown.value = true
  await flushPromises()
  arrive()
  await flushPromises()
  expect(question.value?.tabs.map(({ id }) => id)).toEqual(['a', 'b'])
  expect(picked.value).toBe('')
})

test('a look that failed leaves nothing to approve', async () => {
  const service = new FakeShareService()
  service.error = new Error('gone')
  const { question, picked } = ask(service)
  await flushPromises()
  expect([question.value, picked.value]).toEqual([null, ''])
})
