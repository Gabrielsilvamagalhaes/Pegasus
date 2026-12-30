import { expect, test } from 'vitest'
import { createFrameLoop } from '../frameLoop'
import { FakeFrameClock } from './FakeFrameClock'

function startLoop({ drifts = false, moving = 0 } = {}) {
  const clock = new FakeFrameClock()
  const steps: number[] = []
  const slow: number[] = []
  let left = moving
  const loop = createFrameLoop({
    clock,
    draw: (seconds) => {
      steps.push(seconds)
      left -= 1
      return left > 0
    },
    drifts: () => drifts,
    onSlow: () => slow.push(clock.now),
  })
  return { clock, loop, steps, slow }
}

test('rests until it is woken, and again after it', () => {
  const { clock, loop, steps } = startLoop()
  expect(clock.isAwaited).toBe(false)
  loop.wake(0)
  clock.run(10)
  expect(steps).toEqual([0])
  loop.wake(100)
  clock.run(50)
  expect(steps.length).toBeGreaterThan(6)
  expect(clock.isAwaited).toBe(false)
})

test('goes on while something moves', () => {
  const { clock, loop, steps } = startLoop({ moving: 20 })
  loop.wake(0)
  clock.run(100)
  expect(steps).toHaveLength(20)
})

test('draws about 30 times a second when it only drifts', () => {
  const { clock, loop, steps } = startLoop({ drifts: true })
  loop.wake(0)
  clock.run(60)
  expect(steps.length).toBeGreaterThan(25)
  expect(steps.length).toBeLessThan(35)
})

test('says when frames keep coming slowly', () => {
  const { clock, loop, slow } = startLoop({ drifts: true })
  loop.wake(0)
  clock.run(20, 80)
  expect(slow).toHaveLength(0)
  clock.run(10, 80)
  expect(slow).toHaveLength(1)
})

test('one long pause, as of a hidden window, is not slow', () => {
  const { clock, loop, slow } = startLoop({ drifts: true })
  loop.wake(0)
  clock.run(30, 33)
  clock.run(1, 60_000)
  clock.run(30, 33)
  expect(slow).toHaveLength(0)
})

test('stops', () => {
  const { clock, loop } = startLoop({ drifts: true })
  loop.wake(0)
  loop.stop()
  expect(clock.isAwaited).toBe(false)
})
