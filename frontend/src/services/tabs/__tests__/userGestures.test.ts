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

test('the answer to a question of the connection is no gesture, and the next one is', () => {
  document.body.innerHTML = '<div data-part-of-connecting><button></button></div><input />'
  const untouched = watchUserGestures(window)
  document.querySelector('button')?.dispatchEvent(new Event('click', { bubbles: true }))
  expect(untouched()).toBe(true)

  const stillUntouched = watchUserGestures(window)
  document.querySelector('button')?.dispatchEvent(new Event('click', { bubbles: true }))
  document.querySelector('input')?.dispatchEvent(new Event('keydown', { bubbles: true }))
  expect(stillUntouched()).toBe(false)
  document.body.innerHTML = ''
})
