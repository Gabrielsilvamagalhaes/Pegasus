import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope, ref } from 'vue'
import { dockerError } from '../../../services/docker/__tests__/FakeDockerService'
import { useDockerRead } from '../useDockerRead'

/** Reads whose answers the test gives, in any order. */
function heldReads() {
  const answers: { give(value: string): void; fail(error: Error): void }[] = []
  const ask = () =>
    new Promise<string>((give, fail) => {
      answers.push({ give, fail })
    })
  return { answers, ask }
}

test('reads at once and again when a source changes, and keeps the value until then', async () => {
  const { answers, ask } = heldReads()
  const refreshes = ref(0)
  const { value, isReading } = effectScope().run(() => useDockerRead(ask, [refreshes])) ?? never()
  expect([value.value, isReading.value]).toEqual([null, true])
  answers[0]?.give('one')
  await flushPromises()
  refreshes.value++
  await flushPromises()
  expect([value.value, isReading.value]).toEqual(['one', true])
  answers[1]?.give('two')
  await flushPromises()
  expect([value.value, isReading.value]).toEqual(['two', false])
})

test('a late answer to an earlier question does not count', async () => {
  const { answers, ask } = heldReads()
  const { value, read } = effectScope().run(() => useDockerRead(ask, [])) ?? never()
  void read()
  answers[1]?.give('new')
  await flushPromises()
  answers[0]?.give('old')
  await flushPromises()
  expect(value.value).toBe('new')
})

test('a failure keeps the value, and the next answer clears it', async () => {
  const { answers, ask } = heldReads()
  const { value, failure, read } = effectScope().run(() => useDockerRead(ask, [])) ?? never()
  answers[0]?.give('one')
  await flushPromises()
  void read()
  answers[1]?.fail(dockerError('not_running'))
  await flushPromises()
  expect([value.value, failure.value?.code]).toEqual(['one', 'docker.not_running'])
  void read()
  answers[2]?.give('two')
  await flushPromises()
  expect([value.value, failure.value]).toEqual(['two', null])
})

function never(): never {
  throw new Error('the scope is not active')
}
