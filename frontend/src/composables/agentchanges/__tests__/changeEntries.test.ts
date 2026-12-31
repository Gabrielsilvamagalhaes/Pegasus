import { expect, test } from 'vitest'
import { agentChange } from '../../../services/agentchanges/__tests__/FakeAgentChangesService'
import type { AgentChange } from '../../../types/agentchanges/agentChange'
import { changeEntriesOf, folderTurnsOf, nameInFolder } from '../changeEntries'

const inFolder = (id: number, path: string, over: Partial<AgentChange> = {}): AgentChange =>
  agentChange({ id, path, batch: 'b', batchFolder: '/srv', ...over })

test('puts the files of a folder in one entry, where its newest file was', () => {
  const entries = changeEntriesOf([
    agentChange({ id: 9 }),
    inFolder(8, '/srv/a', { created: true }),
    inFolder(7, '/srv/z'),
    agentChange({ id: 6 }),
    inFolder(5, '/srv/b'),
  ])
  expect(entries.map(({ key }) => key)).toEqual(['file-9', 'folder-b', 'file-6'])
  expect(entries[1]?.folder?.files.map(({ path }) => path)).toEqual(['/srv/b', '/srv/z', '/srv/a'])
})

test('names a file by its path in the folder', () => {
  expect(nameInFolder('/srv', '/srv/a/b')).toBe('a/b')
  expect(nameInFolder('/', '/a')).toBe('a')
  expect(nameInFolder('/srv', '/srv2/a')).toBe('/srv2/a')
})

test('counts what can be undone and redone', () => {
  const turns = folderTurnsOf([
    inFolder(1, '/srv/a'),
    inFolder(2, '/srv/b', { created: true }),
    inFolder(3, '/srv/c', { canTurn: false, missing: 'too_large' }),
    inFolder(4, '/srv/d', { undone: true }),
    inFolder(5, '/srv/e', { undone: true, created: true, canTurn: false }),
  ])
  expect(turns).toMatchObject({ replaced: 1, created: 1, undoneReplaced: 1, undoneCreated: 1 })
  expect(turns.stuck.map(({ id }) => id)).toEqual([3])
  expect(turns.directions).toEqual(['undo', 'redo'])
  expect(folderTurnsOf([]).directions).toEqual([])
})
