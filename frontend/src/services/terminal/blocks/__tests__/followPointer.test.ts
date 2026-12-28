import { expect, test } from 'vitest'
import { followPointer } from '../followPointer'

test('tells the row, but not elsewhere and not while a button is down', () => {
  const container = document.createElement('div')
  const screen = document.createElement('div')
  screen.getBoundingClientRect = () => new DOMRect(0, 100, 800, 240)
  let moves = 0
  const pointer = followPointer(container, screen, () => moves++)
  const rowAfter = (type: string, init: MouseEventInit = {}) => {
    container.dispatchEvent(new MouseEvent(type, init))
    return pointer.rowAt(10)
  }
  expect(pointer.rowAt(10)).toBe(-1)
  expect(rowAfter('mousemove', { clientY: 125 })).toBe(2)
  expect(rowAfter('mousemove', { clientY: 125, buttons: 1 })).toBe(-1)
  expect(rowAfter('mousemove', { clientY: 130 })).toBe(3)
  expect(rowAfter('mouseleave')).toBe(-1)
  expect(moves).toBe(4)
  pointer.stop()
  expect(rowAfter('mousemove', { clientY: 125 })).toBe(-1)
})
