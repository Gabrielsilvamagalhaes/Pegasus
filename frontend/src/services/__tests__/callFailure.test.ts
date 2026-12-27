import { expect, test } from 'vitest'
import { readCallFailure } from '../callFailure'

test('reads the code the backend attached', () => {
  const cause = { code: 'terminal.unreachable', detail: 'timeout' }
  expect(readCallFailure(new Error('call failed', { cause }))).toEqual({ ...cause, params: {} })
})

test.each([
  [new Error('broken'), 'broken'],
  [new Error('broken', { cause: { code: 7 } }), 'broken'],
  ['plain text', 'plain text'],
])('reports %s as unknown', (error, detail) => {
  expect(readCallFailure(error)).toEqual({ code: 'failure.unknown', detail, params: {} })
})
