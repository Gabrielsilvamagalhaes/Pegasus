import { expect, test } from 'vitest'
import { typedPort } from '../typedPort'

const node = { port: 5173, address: '::1', name: 'node' }

test.each(['', '0', '65536', '99999', '80a', '-1', '1.5', '1e3'])('"%s" is no port', (text) => {
  expect(typedPort(text, [node])).toBeNull()
})

test('a number is a port, with the address and name that the server told', () => {
  expect(typedPort(' 4000 ', [node])).toEqual({ port: 4000, address: '127.0.0.1', name: '' })
  expect(typedPort('65535', [])?.port).toBe(65535)
  expect(typedPort('5173', [node])).toEqual(node)
})
