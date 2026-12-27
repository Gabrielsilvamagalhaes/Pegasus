import { expect, test } from 'vitest'
import { endpointText } from '../endpointText'

test.each([
  ['web.example', 22, 'web.example:22'],
  ['203.0.113.7', 2222, '203.0.113.7:2222'],
  ['2001:db8::1', 22, '[2001:db8::1]:22'],
])('writes %s port %i as %s', (address, port, text) => {
  expect(endpointText({ address, port })).toBe(text)
})
