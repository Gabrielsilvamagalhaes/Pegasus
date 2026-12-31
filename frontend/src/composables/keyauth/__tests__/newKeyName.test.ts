import { expect, test } from 'vitest'
import { newKeyName } from '../newKeyName'

test.each([
  ['web-prod-1', 'id_ed25519_web-prod-1'],
  ['Web prod (São Paulo)', 'id_ed25519_Web-prod-S-o-Paulo'],
  ['../etc', 'id_ed25519_etc'],
  ['host.pub', 'id_ed25519_host.pub-key'],
  ['日本', 'id_ed25519'],
  ['', 'id_ed25519'],
])('names the key of %j', (host, name) => {
  expect(newKeyName('ed25519', host)).toBe(name)
})
