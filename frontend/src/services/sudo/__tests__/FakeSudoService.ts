import type { HostId } from '../../../types/hosts/host'
import type { SudoPrompt } from '../../../types/sudo/sudoPrompt'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { SudoService } from '../sudoService'

/** Keeps passwords in memory. `change` plays the backend, `error` fails every call. */
export class FakeSudoService implements SudoService {
  error: Error | null = null
  readonly passwords = new Map<HostId, string>()
  private readonly listeners = new Set<(prompt: SudoPrompt) => void>()

  constructor(private readonly waiting: SudoPrompt[] = []) {}

  /** How many listeners are subscribed. */
  get listening(): number {
    return this.listeners.size
  }

  async hasPassword(id: HostId): Promise<boolean> {
    if (this.error) throw this.error
    return this.passwords.has(id)
  }

  async savePassword(id: HostId, password: string): Promise<void> {
    if (this.error) throw this.error
    this.passwords.set(id, password)
  }

  async forgetPassword(id: HostId): Promise<void> {
    if (this.error) throw this.error
    this.passwords.delete(id)
  }

  async listPrompts(): Promise<SudoPrompt[]> {
    if (this.error) throw this.error
    return this.waiting
  }

  onPromptChanged(listener: (prompt: SudoPrompt) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  change(prompt: SudoPrompt): void {
    for (const listener of [...this.listeners]) listener(prompt)
  }
}
