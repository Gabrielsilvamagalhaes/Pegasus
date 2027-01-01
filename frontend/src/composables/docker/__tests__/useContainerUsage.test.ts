import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, ref } from 'vue'
import {
  dockerError,
  FakeDockerService,
} from '../../../services/docker/__tests__/FakeDockerService'
import { usagePace, useContainerUsage } from '../useContainerUsage'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

/** Measures over the session `a`, in a scope that the test can stop. */
async function readings(docker = new FakeDockerService()) {
  const session = ref<string | null>('a')
  const scope = effectScope()
  const found = scope.run(() => useContainerUsage(docker, () => session.value))
  if (!found) throw new Error('the scope ran nothing; expected the readings')
  await vi.advanceTimersByTimeAsync(0)
  return { docker, session, scope, ...found }
}

test('measures again after each pace', async () => {
  const { docker, usage } = await readings()
  expect(usage.value?.cores).toBe(4)
  await vi.advanceTimersByTimeAsync(usagePace - 1)
  expect(docker.measured).toHaveLength(1)
  await vi.advanceTimersByTimeAsync(1)
  expect(docker.measured).toHaveLength(2)
})

test('the time that Docker takes is part of the pace, and it always rests', async () => {
  const docker = new FakeDockerService()
  const startedAt: number[] = []
  const takes = [2000, 9000, 0]
  docker.usage = async () => {
    const taken = takes[startedAt.length] ?? 0
    startedAt.push(Date.now())
    await new Promise((resolve) => setTimeout(resolve, taken))
    return docker.usageFound
  }
  await readings(docker)
  await vi.advanceTimersByTimeAsync(15_000)
  const [first = 0, ...others] = startedAt
  expect(others.map((at) => at - first)).toEqual([usagePace, usagePace + 10_000])
})

test('a failure takes the numbers away and is tried again', async () => {
  const { docker, usage, failure } = await readings()
  docker.usageError = dockerError('refused')
  await vi.advanceTimersByTimeAsync(usagePace)
  expect([usage.value, failure.value?.code]).toEqual([null, 'docker.refused'])
  docker.usageError = null
  await vi.advanceTimersByTimeAsync(usagePace)
  expect([usage.value?.cores, failure.value]).toEqual([4, null])
})

test('without a session nothing is measured, and the next one goes on', async () => {
  const { docker, session, usage } = await readings()
  session.value = null
  await vi.advanceTimersByTimeAsync(10 * usagePace)
  expect(docker.measured).toEqual(['a'])
  expect(usage.value).not.toBeNull()
  session.value = 'b'
  await vi.advanceTimersByTimeAsync(0)
  expect(docker.measured).toEqual(['a', 'b'])
})

test('the end of the scope ends the measuring', async () => {
  const { docker, scope } = await readings()
  scope.stop()
  await vi.advanceTimersByTimeAsync(10 * usagePace)
  expect(docker.measured).toHaveLength(1)
})
