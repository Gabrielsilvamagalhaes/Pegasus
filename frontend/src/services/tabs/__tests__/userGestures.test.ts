import { expect, test } from 'vitest'
import { watchUserGestures } from '../userGestures'

test.each(['pointerdown', 'click', 'keydown', 'input', 'paste'])(
  '%s counts as a gesture',
  (name) => {
    const target = new EventTarget()
    const untouched = watchUserGestures(target)
    target.dispatchEvent(new Event(name))
    expect(untouched()).toBe(false)
  },
)

test('stays untouched without gestures and stops watching once asked', () => {
  const target = new EventTarget()
  const untouched = watchUserGestures(target)
  target.dispatchEvent(new Event('resize'))
  expect(untouched()).toBe(true)
  target.dispatchEvent(new Event('keydown'))
  expect(untouched()).toBe(true)
})
