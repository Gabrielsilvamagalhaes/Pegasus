import type { TabAccess } from '../../../types/share/share'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { ShareService } from '../shareService'

/**
 * Keeps the access of each tab, `open` for those it was not told of. Set `error` to make
 * every call reject with it, and `answering` to hold back the answers until it resolves.
 */
export class FakeShareService implements ShareService {
  error: Error | null = null
  answering: Promise<void> = Promise.resolve()
  readonly shown: (TerminalSessionId | null)[] = []
  /** What the user chose, as "private <tab>" and "open <tab>". */
  readonly choices: string[] = []

  constructor(public accesses: Partial<Record<TerminalSessionId, TabAccess>> = {}) {}

  async tabAccess(id: TerminalSessionId): Promise<TabAccess> {
    const access = this.accesses[id] ?? 'open'
    await this.answering
    if (this.error) throw this.error
    return access
  }

  async setPrivate(id: TerminalSessionId, isPrivate: boolean): Promise<void> {
    if (this.error) throw this.error
    const access = isPrivate ? 'private' : 'open'
    this.accesses = { ...this.accesses, [id]: access }
    this.choices.push(`${access} ${id}`)
  }

  async noteShownTab(id: TerminalSessionId | null): Promise<void> {
    if (this.error) throw this.error
    this.shown.push(id)
  }
}
