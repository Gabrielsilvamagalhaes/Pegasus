import { expect, test } from 'vitest'
import { typedOption } from '../typedOption'

const hosts = ['backup', 'web-1', 'web-2', 'Work']

test.each([
  ['a letter goes to the first after the current one', 'w', 1, 2],
  ['the same letter again goes on', 'ww', 2, 3],
  ['after the last it starts again', 'w', 3, 1],
  ['more letters of a word stay on it', 'web', 2, 2],
  ['more letters leave what no longer fits', 'wo', 1, 3],
  ['nothing is current yet', 'b', -1, 0],
  ['nothing starts with it', 'x', 0, -1],
])('%s', (_, typed, from, found) => {
  expect(typedOption(hosts, typed, from)).toBe(found)
})

test('an empty list has none', () => {
  expect(typedOption([], 'a', -1)).toBe(-1)
})
