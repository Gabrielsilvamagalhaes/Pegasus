import { expect, test } from 'vitest'
import {
  type CommandHistoryBindings,
  createWailsCommandHistoryService,
} from '../wailsCommandHistoryService'

class FakeCommandHistoryBindings implements CommandHistoryBindings {
  commands: string[] | null = null

  async UsedCommands(): Promise<string[] | null> {
    return this.commands
  }

  async RememberCommand(_: string, command: string): Promise<boolean> {
    this.commands = [command]
    return true
  }

  async ForgetCommands(): Promise<void> {
    this.commands = null
  }
}

test('keeps, lists and forgets the commands of a host', async () => {
  const service = createWailsCommandHistoryService(new FakeCommandHistoryBindings())
  expect(await service.remember('a', 'ls')).toBe(true)
  expect(await service.list('a')).toEqual(['ls'])
  await service.forget('a')
  expect(await service.list('a')).toEqual([])
})
