import { expect, test } from 'vitest'
import { readCallFailure } from '../callFailure'

test('reads the code the backend attached', () => {
  const error = new Error('call failed', { cause: { code: 'unreachable', detail: 'timeout' } })
  expect(readCallFailure(error)).toEqual({ code: 'unreachable', detail: 'timeout' })
})

test.each([
  [new Error('broken'), 'broken'],
  [new Error('broken', { cause: { code: 7 } }), 'broken'],
  ['plain text', 'plain text'],
])('reports %s as unknown', (error, detail) => {
  expect(readCallFailure(error)).toEqual({ code: 'unknown', detail })
})
