import type { HostId } from '../../../types/hosts/host'
import type { CommandHistoryService } from '../commandHistoryService'

/** Keeps commands in memory, but none in `refused`. Set `error` to make calls reject. */
export class FakeCommandHistoryService implements CommandHistoryService {
  error: Error | null = null
  readonly refused = new Set<string>()
  readonly commands: Record<HostId, string[]> = {}

  async list(id: HostId): Promise<string[]> {
    if (this.error) throw this.error
    return [...(this.commands[id] ?? [])]
  }

  async remember(id: HostId, command: string): Promise<boolean> {
    if (this.error) throw this.error
    if (this.refused.has(command)) return false
    this.commands[id] = [command, ...(this.commands[id] ?? [])]
    return true
  }

  async forget(id: HostId): Promise<void> {
    if (this.error) throw this.error
    delete this.commands[id]
  }
}
