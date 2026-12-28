import { expect, test } from 'vitest'
import { editedAllowlist } from '../allowlistEdit'

test.each([
  ['what was typed, in its order', ['ls', 'pwd'], ['ls', 'pwd'], ['uptime', 'ls']],
  ['a new line on a list that lost another', ['ls'], ['ls', 'make test'], ['ls', 'uptime']],
])('keeps %s', (_, stored, shown, typed) => {
  expect(editedAllowlist(stored, shown, typed)).toEqual(typed)
})

test('a line the host lost with its login does not come back', () => {
  const shown = ['ls', 'make test']
  expect(editedAllowlist(['ls'], shown, ['ls', 'make test', 'uptime'])).toEqual(['ls', 'uptime'])
})
