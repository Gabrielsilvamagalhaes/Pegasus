import { expect, test } from 'vitest'
import { agentChange } from '../../../services/agentchanges/__tests__/FakeAgentChangesService'
import { fileNameOf, folderOf, statusOf } from '../changeWords'

test('splits a path', () => {
  expect([fileNameOf('/etc/nginx/a.conf'), folderOf('/etc/nginx/a.conf')]).toEqual([
    'a.conf',
    '/etc/nginx',
  ])
  expect([fileNameOf('/motd'), folderOf('/motd')]).toEqual(['motd', '/'])
  expect(fileNameOf('/a/b\u202Ec')).not.toContain('\u202E')
})

test.each([
  [{}, 'replaced'],
  [{ created: true }, 'created'],
  [{ undone: true }, 'undone'],
  [{ undone: true, created: true }, 'undoneCreated'],
  [{ reach: 'saved' }, 'notConnected'],
  [{ reach: 'gone' }, 'gone'],
  [{ canTurn: false, missing: 'too_large' }, 'missing.too_large'],
  [{ canTurn: false }, 'missing.unreadable'],
] as const)('tells of %o that it is %s', (over, status) => {
  expect(statusOf(agentChange(over))).toBe(status)
})
