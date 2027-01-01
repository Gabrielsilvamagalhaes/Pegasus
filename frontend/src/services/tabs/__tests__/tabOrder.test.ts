import { expect, test } from 'vitest'
import { edgeScroll, landingAt, movedInOrder } from '../tabOrder'

const entries = [['a', 'b'], ['c'], ['d']]

test.each<[string[], number, string]>([
  [['a', 'b'], 2, 'cabd'],
  [['a', 'b'], 3, 'cdab'],
  [['d'], 0, 'dabc'],
  [['d'], 1, 'abdc'],
  [['c'], 1, 'abcd'],
  [['c'], 2, 'abcd'],
  // One of two that are together leaves the other where it was.
  [['a'], 0, 'abcd'],
  [['a'], 1, 'bacd'],
  [['b'], 3, 'acdb'],
])('%j before the entry %i', (moving, index, order) => {
  expect(movedInOrder(entries, moving, index).join('')).toBe(order)
})

test.each([
  [-20, 0],
  [24, 0],
  [26, 1],
  [80, 2],
  [900, 2],
])('at %i it lands at %i', (y, index) => {
  const rows = [
    { top: 0, bottom: 50 },
    { top: 50, bottom: 100 },
  ]
  expect(landingAt(rows, y)).toBe(index)
})

test('scrolls faster the closer it is to an edge', () => {
  const list = { top: 100, bottom: 300 }
  expect([90, 102, 120, 200, 280, 298].map((y) => edgeScroll(list, y))).toEqual([
    -7, -7, -2, 0, 2, 7,
  ])
})
