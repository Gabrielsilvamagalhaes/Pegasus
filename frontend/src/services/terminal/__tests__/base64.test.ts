import { expect, test } from 'vitest'
import { decodeBase64, encodeBase64 } from '../base64'

test('every byte value survives a round trip', () => {
  const bytes = Uint8Array.from({ length: 256 }, (_, value) => value)
  expect(decodeBase64(encodeBase64(bytes))).toEqual(bytes)
})

test('matches the encoding of Go encoding/json', () => {
  expect(encodeBase64(new TextEncoder().encode('ls\r'))).toBe('bHMN')
})
