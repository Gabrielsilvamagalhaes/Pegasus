import { expect, test } from 'vitest'
import { releaseAddress } from '../releasePages'

test('a version cannot lead to another page', () => {
  const pages = 'https://github.com/Gabrielsilvamagalhaes/Pegasus/releases/tag/v'
  expect(releaseAddress('0.11.0')).toBe(`${pages}0.11.0`)
  expect(releaseAddress('/../x?y')).toBe(`${pages}%2F..%2Fx%3Fy`)
})
