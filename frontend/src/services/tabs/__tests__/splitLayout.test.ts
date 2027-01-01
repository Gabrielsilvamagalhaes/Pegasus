import { describe, expect, test } from 'vitest'
import type { SplitLayout, SplitNode, SplitSide } from '../../../types/tabs/split'
import {
  boxesOf,
  companionOf,
  halfAt,
  placeAt,
  placedBeside,
  splitsWithout,
  tabsIn,
  tabToThe,
  withColumn,
  withoutTab,
  withShare,
} from '../splitLayout'

const row = (first: SplitLayout, second: SplitLayout, share = 0.5): SplitNode => ({
  way: 'row',
  share,
  first,
  second,
})
const column = (first: SplitLayout, second: SplitLayout, share = 0.5): SplitNode => ({
  ...row(first, second, share),
  way: 'column',
})
/** a at the left; b over c at the right. */
const three = row('a', column('b', 'c'), 0.4)

test('lists the tabs from the left and from the top', () => {
  expect(tabsIn(three)).toEqual(['a', 'b', 'c'])
  expect(tabsIn('a')).toEqual(['a'])
})

test.each<[string, SplitLayout, string, SplitLayout | null]>([
  ['the companion takes the room', row('a', 'b'), 'a', 'b'],
  ['the rest keeps its shape', three, 'b', row('a', 'c', 0.4)],
  ['a part that is a split moves up', three, 'a', column('b', 'c')],
  ['nothing is left', 'a', 'a', null],
  ['a tab it does not have', three, 'x', three],
])('taking a tab out: %s', (_, layout, tabId, expected) => {
  expect(withoutTab(layout, tabId)).toEqual(expected)
})

test('a layout that did not have the tab stays the same object', () => {
  expect(withoutTab(three, 'x')).toBe(three)
})

test.each<[SplitSide, SplitLayout]>([
  ['left', row('new', 'a')],
  ['right', row('a', 'new')],
  ['up', column('new', 'a')],
  ['down', column('a', 'new')],
])('puts a tab at the %s', (side, expected) => {
  expect(placedBeside('a', 'new', { tabId: 'a', side })).toEqual(expected)
})

test('splits only the part of the tab it goes beside', () => {
  const placed = placedBeside(three, 'new', { tabId: 'c', side: 'right' })
  expect(placed).toEqual(row('a', column('b', row('c', 'new')), 0.4))
})

test('one more column makes those beside it as wide', () => {
  const widths = (layout: SplitLayout) =>
    [...boxesOf(layout).panes.values()].map(({ width }) => Number(width.toFixed(4)))
  const columns = withColumn(withColumn(row('a', 'b', 0.8), 'c', 'a'), 'd', 'a')
  expect(tabsIn(columns)).toEqual(['a', 'd', 'c', 'b'])
  expect(widths(columns)).toEqual([0.25, 0.25, 0.25, 0.25])
  // c is under b: the line between a and those two stays where the user put it.
  expect(widths(withColumn(three, 'd', 'c'))).toEqual([0.4, 0.6, 0.3, 0.3])
})

test('changes the size of one split', () => {
  expect(withShare(three, [], 0.7)).toEqual(row('a', column('b', 'c'), 0.7))
  expect(withShare(three, ['second'], 0.7)).toEqual(row('a', column('b', 'c', 0.7), 0.4))
  // The split can be gone by the time that a drag says its size.
  expect(withShare(three, ['first'], 0.7)).toBe(three)
})

test('measures each tab and each line', () => {
  const { panes, lines } = boxesOf(three)
  expect(Object.fromEntries(panes)).toEqual({
    a: { left: 0, top: 0, width: 0.4, height: 1 },
    b: { left: 0.4, top: 0, width: 0.6, height: 0.5 },
    c: { left: 0.4, top: 0.5, width: 0.6, height: 0.5 },
  })
  expect(lines).toEqual([
    { path: [], way: 'row', share: 0.4, box: { left: 0, top: 0, width: 1, height: 1 } },
    {
      path: ['second'],
      way: 'column',
      share: 0.5,
      box: { left: 0.4, top: 0, width: 0.6, height: 1 },
    },
  ])
})

describe('the tab at a side', () => {
  const four = row(column('a', 'b'), column('c', 'd'))
  test.each<[SplitSide, string, string | null]>([
    ['right', 'a', 'c'],
    ['right', 'b', 'd'],
    ['left', 'd', 'b'],
    ['down', 'a', 'b'],
    ['up', 'd', 'c'],
    ['up', 'a', null],
    ['left', 'x', null],
  ])('%s of %s', (side, from, expected) => {
    expect(tabToThe(side, four, from)).toBe(expected)
  })
})

test.each<[string, number, number, ReturnType<typeof placeAt>]>([
  ['the left edge', 0.02, 0.5, { tabId: 'a', side: 'left' }],
  ['the right of the first', 0.38, 0.5, { tabId: 'a', side: 'right' }],
  ['the bottom', 0.7, 0.98, { tabId: 'c', side: 'down' }],
  ['the top', 0.7, 0.02, { tabId: 'b', side: 'up' }],
  ['outside', 1.2, 0.5, null],
])('finds the place at %s', (_, x, y, expected) => {
  expect(placeAt(boxesOf(three).panes, x, y)).toEqual(expected)
})

test('a dropped terminal takes half of the box', () => {
  const box = { left: 0.4, top: 0, width: 0.6, height: 1 }
  expect(halfAt(box, 'down')).toEqual({ ...box, top: 0.5, height: 0.5 })
  expect(halfAt(box, 'left')).toEqual({ ...box, width: 0.3 })
})

test('a split with one tab left is no split', () => {
  const other = row('x', 'y')
  expect(splitsWithout([other, three], 'x')).toEqual([three])
  expect(splitsWithout([other, three], 'b')).toEqual([other, row('a', 'c', 0.4)])
})

test.each([
  ['a', 'b'],
  ['b', 'c'],
  ['c', 'b'],
  ['x', null],
])('the room of %s goes to %s', (leaving, expected) => {
  expect(companionOf(three, leaving)).toBe(expected)
})
