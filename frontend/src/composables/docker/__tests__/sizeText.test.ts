import { expect, test } from 'vitest'
import { sizeText } from '../sizeText'

test.each([
  ['1.18GB', '1.18 GB'],
  ['0B', '0 B'],
  ['', ''],
  ['N/A', 'N/A'],
])('writes %j as %j', (size, text) => {
  expect(sizeText(size)).toBe(text)
})
