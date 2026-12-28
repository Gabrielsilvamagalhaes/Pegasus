import { expect, test } from 'vitest'
import type { Host } from '../../../types/hosts/host'
import { isFound, parseTarget, targetText } from '../hostSearch'

const web: Host = {
  id: 'w',
  name: 'web-1',
  address: '10.0.0.7',
  port: 2222,
  user: 'deploy',
  tags: ['Prod', 'eu'],
}

test.each([
  ['deploy@10.0.0.7', { user: 'deploy', address: '10.0.0.7', port: 22 }],
  [' deploy@web.example:2222 ', { user: 'deploy', address: 'web.example', port: 2222 }],
  ['deploy@[2001:db8::7]:2222', { user: 'deploy', address: '2001:db8::7', port: 2222 }],
  ['deploy@[::1]', { user: 'deploy', address: '::1', port: 22 }],
])('reads the target %s', (typed, target) => {
  expect(parseTarget(typed)).toEqual(target)
})

test.each([
  '',
  'web-1',
  'deploy@',
  '@web',
  'deploy@web:',
  'deploy@web:0',
  'deploy@web:65536',
  'deploy@web:ssh',
  'deploy@2001:db8::7',
  'deploy@web extra',
  'a@b@c',
])('%s is no target', (typed) => {
  expect(parseTarget(typed)).toBeNull()
})

test('a target is read back as it was written', () => {
  const target = { user: 'ops', address: '2001:db8::7', port: 22 }
  expect(parseTarget(targetText(target))).toEqual(target)
})

test.each([
  ['', true],
  ['WEB', true],
  ['prod web', true],
  ['deploy@10.0', true],
  ['prod db', false],
])('finds web-1 by "%s": %s', (typed, found) => {
  expect(isFound(web, typed)).toBe(found)
})
