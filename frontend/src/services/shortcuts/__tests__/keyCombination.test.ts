import { expect, test } from 'vitest'
import { combinationOf, heldModifiers } from '../keyCombination'

const none = { ctrlKey: false, shiftKey: false, altKey: false, metaKey: false }
const ctrl = { ...none, ctrlKey: true }
const ctrlShift = { ...ctrl, shiftKey: true }

test.each([
  [{ ...ctrlShift, key: 'P' }, 'Ctrl+Shift+P'],
  [{ ...ctrlShift, key: 'p' }, 'Ctrl+Shift+P'],
  [{ ...ctrl, key: 'c' }, 'Ctrl+C'],
  [{ ...ctrlShift, altKey: true, key: 'c' }, 'Ctrl+Alt+Shift+C'],
  // Shift is what makes a + on many keyboards.
  [{ ...ctrlShift, key: '+' }, 'Ctrl++'],
  [{ ...ctrl, key: '+' }, 'Ctrl++'],
  [{ ...ctrl, key: ',' }, 'Ctrl+,'],
  [{ ...none, key: 'ArrowRight' }, 'Right'],
  [{ ...none, shiftKey: true, key: 'Tab' }, 'Shift+Tab'],
  [{ ...none, shiftKey: true, key: 'Insert' }, 'Shift+Insert'],
  [{ ...ctrlShift, key: ' ' }, 'Ctrl+Shift+Space'],
  [{ ...ctrl, key: 'PageDown' }, 'Ctrl+PageDown'],
  [{ ...ctrl, key: 'Control' }, null],
  [{ ...none, metaKey: true, key: 'l' }, null],
  [{ ...none, key: 'Dead' }, null],
])('writes %o as %s', (pressed, combination) => {
  expect(combinationOf(pressed)).toBe(combination)
})

test('names the held modifiers in one order', () => {
  expect(heldModifiers({ shiftKey: true, altKey: true, ctrlKey: true })).toEqual([
    'Ctrl',
    'Alt',
    'Shift',
  ])
})

test('reads an event of a browser, which has its properties in the prototype', () => {
  const pressed = { key: 'p', ctrlKey: true, shiftKey: true, altKey: true, metaKey: false }
  expect(combinationOf(Object.create(pressed))).toBe('Ctrl+Alt+Shift+P')
})
