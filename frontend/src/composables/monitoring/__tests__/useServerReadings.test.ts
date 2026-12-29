import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import {
  FakeMonitoringService,
  monitoringError,
} from '../../../services/monitoring/__tests__/FakeMonitoringService'
import { readingPauses, useServerReadings } from '../useServerReadings'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

/** Reads over the session `a`, in a scope that the test can stop. */
async function readings(service = new FakeMonitoringService()) {
  const session = ref<string | null>('a')
  const scope = effectScope()
  const found = scope.run(() => useServerReadings(service, () => session.value))
  if (!found) throw new Error('the scope ran nothing; expected the readings')
  await vi.advanceTimersByTimeAsync(0)
  return { service, session, scope, ...found }
}

test('the second reading comes soon, as it tells how busy the CPU is', async () => {
  const { service, cpu, memory } = await readings()
  expect([cpu.value.length, memory.value.length]).toEqual([0, 1])
  await vi.advanceTimersByTimeAsync(readingPauses.first)
  expect(cpu.value.map(({ share }) => share)).toEqual([0.5])
  await vi.advanceTimersByTimeAsync(readingPauses.usual - 1)
  expect(service.asked).toHaveLength(2)
  await vi.advanceTimersByTimeAsync(1)
  expect(service.asked).toHaveLength(3)
})

test('a failure keeps the numbers and is tried again', async () => {
  const { service, reading, failure } = await readings()
  service.error = monitoringError('unknown')
  await vi.advanceTimersByTimeAsync(readingPauses.first)
  expect(failure.value?.code).toBe('monitoring.unknown')
  expect(reading.value?.cpu.cores).toBe(4)
  service.error = null
  await vi.advanceTimersByTimeAsync(readingPauses.usual)
  expect(failure.value).toBeNull()
})

test('a server without Linux is asked once', async () => {
  const service = new FakeMonitoringService()
  service.error = monitoringError('not_linux', { said: 'FreeBSD' })
  await readings(service)
  await vi.advanceTimersByTimeAsync(10 * readingPauses.usual)
  expect(service.asked).toEqual(['a'])
})

test('without a session nothing is read, and the next one goes on', async () => {
  const { service, session, reading, memory } = await readings()
  session.value = null
  await vi.advanceTimersByTimeAsync(10 * readingPauses.usual)
  expect(service.asked).toEqual(['a'])
  expect(reading.value).not.toBeNull()
  session.value = 'b'
  await vi.advanceTimersByTimeAsync(0)
  expect(service.asked).toEqual(['a', 'b'])
  expect(memory.value).toHaveLength(2)
})

test('an answer that comes after its session ended does not count', async () => {
  const service = new FakeMonitoringService()
  const release = service.hold()
  const { session, reading } = await readings(service)
  session.value = null
  await nextTick()
  release()
  await vi.advanceTimersByTimeAsync(0)
  expect(service.asked).toEqual(['a'])
  expect(reading.value).toBeNull()
})

test('the end of the scope ends the reading', async () => {
  const { service, scope } = await readings()
  scope.stop()
  await vi.advanceTimersByTimeAsync(10 * readingPauses.usual)
  expect(service.asked).toHaveLength(1)
})
