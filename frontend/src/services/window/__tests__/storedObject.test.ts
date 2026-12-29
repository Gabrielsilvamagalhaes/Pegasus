import { expect, test } from 'vitest'
import { readStoredObject } from '../storedObject'

test.each([
  ['{"a":1}', { a: 1 }],
  [null, {}],
  ['[1]', {}],
  ['null', {}],
  ['{broken', {}],
])('reads %s as %o', (saved, expected) => {
  expect(readStoredObject({ getItem: () => saved }, 'pegasus.any')).toEqual(expected)
})
