import { expect, test } from 'vitest'
import { isNamedVolume, shortVolumeName } from '../volumeNames'

const random = '0d68e45bcb0c9687e603268ca5226e0af99856654cb291b9b03e6924543582f5'

test.each([
  ['shop_mysql', true, 'shop_mysql'],
  ['deadbeef', true, 'deadbeef'],
  [`${random}a`, true, `${random}a`],
  [random, false, '0d68e45bcb0c'],
])('%s', (name, isNamed, short) => {
  expect(isNamedVolume(name)).toBe(isNamed)
  expect(shortVolumeName(name)).toBe(short)
})
