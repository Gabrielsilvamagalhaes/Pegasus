import type { SuggestedCommands } from '../../../types/commandhistory/suggestedCommands'
import type { HostId } from '../../../types/hosts/host'
import type { CommandHistoryService } from '../commandHistoryService'

/** Keeps commands in memory, but none in `refused`. Set `error` to make calls reject. */
export class FakeCommandHistoryService implements CommandHistoryService {
  error: Error | null = null
  readonly refused = new Set<string>()
  /** Those that ran. */
  readonly commands: Record<HostId, string[]> = {}
  readonly added: Record<HostId, string[]> = {}

  async list(id: HostId): Promise<SuggestedCommands> {
    this.failIfAsked()
    return { added: [...(this.added[id] ?? [])], ran: [...(this.commands[id] ?? [])] }
  }

  async remember(id: HostId, command: string): Promise<boolean> {
    this.failIfAsked()
    if (this.refused.has(command)) return false
    this.commands[id] = [command, ...(this.commands[id] ?? [])]
    return true
  }

  async add(id: HostId, command: string): Promise<void> {
    await this.remove(id, command)
    this.added[id] = [command.trim(), ...(this.added[id] ?? [])]
  }

  async replace(id: HostId, old: string, command: string): Promise<void> {
    this.failIfAsked()
    const added = this.added[id] ?? []
    if (!added.includes(old)) {
      await this.remove(id, old)
      return this.add(id, command)
    }
    this.added[id] = added.map((known) => (known === old ? command : known))
  }

  async remove(id: HostId, command: string): Promise<void> {
    this.failIfAsked()
    const isOther = (known: string) => known !== command
    this.added[id] = (this.added[id] ?? []).filter(isOther)
    this.commands[id] = (this.commands[id] ?? []).filter(isOther)
  }

  async forget(id: HostId): Promise<void> {
    this.failIfAsked()
    delete this.commands[id]
  }

  private failIfAsked(): void {
    if (this.error) throw this.error
  }
}
