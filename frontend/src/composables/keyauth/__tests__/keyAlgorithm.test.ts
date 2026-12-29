import { expect, test } from 'vitest'
import { keyAlgorithmName } from '../keyAlgorithm'

test.each([
  ['ssh-ed25519', 'ed25519'],
  ['ssh-rsa', 'rsa'],
  ['ecdsa-sha2-nistp256', 'ecdsa'],
  ['ssh-dss', 'dsa'],
  ['', 'other'],
])('names %s as %s', (ssh, name) => {
  expect(keyAlgorithmName(ssh)).toBe(name)
})
