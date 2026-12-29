import { expect, test } from 'vitest'
import type { HexColor } from '../../../types/themes/theme'
import {
  contrastOf,
  hexColorOf,
  isLightColor,
  lowestContrast,
  mixColors,
  readableColor,
} from '../hexColor'

test.each([
  ['#12161F', '#12161f'],
  ['#12161', null],
  ['12161f', null],
  ['#12161g', null],
  ['#12161f; }', null],
  [undefined, null],
])('reads %s as %s', (typed, color) => expect(hexColorOf(typed)).toBe(color))

test('mixes from one color to the other', () => {
  expect(mixColors('#000000', '#ffffff', 0.5)).toBe('#808080')
  expect(mixColors('#102030', '#ffffff', 0)).toBe('#102030')
  expect(mixColors('#102030', '#ffffff', 1)).toBe('#ffffff')
})

test('counts contrast as WCAG does, in any order', () => {
  expect(contrastOf('#000000', '#ffffff')).toBeCloseTo(21)
  expect(contrastOf('#ffffff', '#767676')).toBeCloseTo(4.54, 2)
  expect(lowestContrast('#ffffff', ['#000000', '#ffffff'])).toBeCloseTo(1)
})

test.each<[HexColor, boolean]>([
  ['#ffffff', true],
  ['#fdf6e3', true],
  ['#12161f', false],
])('%s is light: %s', (color, isLight) => expect(isLightColor(color)).toBe(isLight))

test('goes no further than a text needs to be read', () => {
  expect(readableColor('#e8ecf4', '#ffffff', ['#12161f'])).toBe('#e8ecf4')
  const readable = readableColor('#3a4a6c', '#ffffff', ['#12161f'])
  expect(contrastOf(readable, '#12161f')).toBeGreaterThanOrEqual(4.5)
  expect(contrastOf(readable, '#12161f')).toBeLessThan(5)
})

test('gives the end of the way when no color of it can be read', () => {
  expect(readableColor('#808080', '#ffffff', ['#000000', '#ffffff'])).toBe('#ffffff')
})
