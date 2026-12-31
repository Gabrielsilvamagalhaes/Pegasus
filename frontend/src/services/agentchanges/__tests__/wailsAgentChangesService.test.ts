import { expect, test } from 'vitest'
import { fileComparison } from '../../linediff/__tests__/fileComparison'
import type { SentComparison } from '../../linediff/readComparison'
import {
  type AgentChangesBindings,
  createWailsAgentChangesService,
  type SentAgentChange,
  type SentBatchOutcome,
  type SentOutcome,
} from '../wailsAgentChangesService'
import { agentChange } from './FakeAgentChangesService'

class FakeAgentChangesBindings implements AgentChangesBindings {
  changes: SentAgentChange[] | null = null
  outcome: SentOutcome = { changed: null }
  readonly calls: (string | number)[][] = []

  async ListAgentChanges(): Promise<SentAgentChange[] | null> {
    return this.changes
  }

  async AgentChangeDifference(): Promise<SentComparison> {
    return fileComparison()
  }

  async UndoAgentChange(id: number, seen: string): Promise<SentOutcome> {
    this.calls.push(['undo', id, seen])
    return this.outcome
  }

  async RedoAgentChange(id: number, seen: string): Promise<SentOutcome> {
    this.calls.push(['redo', id, seen])
    return this.outcome
  }

  async UndoAgentBatch(batch: string): Promise<SentBatchOutcome> {
    this.calls.push(['undo folder', batch])
    return { turned: 2, changed: null, failed: ['/srv/a'] }
  }

  async RedoAgentBatch(batch: string): Promise<SentBatchOutcome> {
    this.calls.push(['redo folder', batch])
    return { turned: 3, changed: null, failed: null }
  }

  async DeleteAgentChanges(): Promise<void> {
    this.calls.push(['delete'])
  }
}

function service() {
  const bindings = new FakeAgentChangesBindings()
  const listeners = new Map<string, () => void>()
  const events = {
    On: (name: string, listener: () => void) => {
      listeners.set(name, listener)
      return () => listeners.delete(name)
    },
  }
  return { bindings, listeners, changes: createWailsAgentChangesService(bindings, events) }
}

test('reads the list, also without changes', async () => {
  const { bindings, changes } = service()
  expect(await changes.list()).toEqual([])
  bindings.changes = [agentChange()]
  expect(await changes.list()).toEqual([agentChange({ at: expect.any(Number) })])
})

test('offers no undo for a reach or a reason it does not know', async () => {
  const { bindings, changes } = service()
  bindings.changes = [{ ...agentChange(), reach: 'by_boat', missing: 'eaten' }]
  expect(await changes.list()).toMatchObject([{ reach: 'gone', missing: 'unreadable' }])
})

test('undoes, redoes and tells what was found', async () => {
  const { bindings, changes } = service()
  expect(await changes.turn('undo', 1, '')).toBeNull()
  const found = { exists: true, modifiedAt: 5, version: 'v2', effect: fileComparison() }
  bindings.outcome = { changed: found }
  expect(await changes.turn('redo', 1, 'v1')).toEqual(found)
  await changes.deleteAll()
  expect(bindings.calls).toEqual([['undo', 1, ''], ['redo', 1, 'v1'], ['delete']])
})

test('tells that the list changed until nobody listens', () => {
  const { listeners, changes } = service()
  let count = 0
  const stop = changes.onChanged(() => count++)
  listeners.get('agentchanges:changed')?.()
  stop()
  expect(count).toBe(1)
  expect(listeners.size).toBe(0)
})

test('undoes and redoes a folder', async () => {
  const { bindings, changes } = service()
  expect(await changes.turnBatch('undo', 'b1')).toEqual({
    turned: 2,
    changed: [],
    failed: ['/srv/a'],
  })
  expect(await changes.turnBatch('redo', 'b1')).toMatchObject({ turned: 3, failed: [] })
  expect(bindings.calls).toEqual([
    ['undo folder', 'b1'],
    ['redo folder', 'b1'],
  ])
})
