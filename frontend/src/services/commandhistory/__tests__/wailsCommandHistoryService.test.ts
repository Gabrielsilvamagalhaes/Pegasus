import { expect, test } from 'vitest'
import {
  type CommandHistoryBindings,
  createWailsCommandHistoryService,
} from '../wailsCommandHistoryService'

/** Records the calls, and answers with nothing kept. */
class FakeCommandHistoryBindings implements CommandHistoryBindings {
  readonly calls: string[][] = []

  async SuggestedCommands(id: string) {
    this.calls.push(['list', id])
    return { added: null, ran: ['ls'] }
  }

  async RememberCommand(...call: [string, string]): Promise<boolean> {
    this.calls.push(['remember', ...call])
    return true
  }

  async AddCommand(...call: [string, string]): Promise<void> {
    this.calls.push(['add', ...call])
  }

  async ReplaceCommand(...call: [string, string, string]): Promise<void> {
    this.calls.push(['replace', ...call])
  }

  async RemoveCommand(...call: [string, string]): Promise<void> {
    this.calls.push(['remove', ...call])
  }

  async ForgetCommands(id: string): Promise<void> {
    this.calls.push(['forget', id])
  }
}

test('passes each call on to Go, and reads no list as an empty one', async () => {
  const bindings = new FakeCommandHistoryBindings()
  const service = createWailsCommandHistoryService(bindings)
  expect(await service.list('a')).toEqual({ added: [], ran: ['ls'] })
  expect(await service.remember('a', 'ls')).toBe(true)
  await service.add('a', 'df')
  await service.replace('a', 'df', 'df -h')
  await service.remove('a', 'ls')
  await service.forget('a')
  expect(bindings.calls).toEqual([
    ['list', 'a'],
    ['remember', 'a', 'ls'],
    ['add', 'a', 'df'],
    ['replace', 'a', 'df', 'df -h'],
    ['remove', 'a', 'ls'],
    ['forget', 'a'],
  ])
})
