import { expect, test } from 'vitest'
import { longSize, roundSize, shortSize } from '../fileSize'

test.each([
  [0, '0 bytes'],
  [900, '900 bytes'],
  [1500, '1 KB'],
  [318.4 * 1024 ** 2, '318 MB'],
  [1.24 * 1024 ** 3, '1.2 GB'],
  [3 * 1024 ** 4, '3.0 TB'],
])('a round size of %d bytes', (bytes, text) => {
  expect(roundSize(bytes)).toBe(text)
})

test('the other sizes keep a fraction', () => {
  expect([longSize(1500), shortSize(1500)]).toEqual(['1.5 KB', '1.5K'])
})
