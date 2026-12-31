import type {
  AgentChange,
  BatchOutcome,
  ChangedSince,
  TurnDirection,
} from '../../../types/agentchanges/agentChange'
import type { FileComparison } from '../../../types/linediff/lineDiff'
import { fileComparison } from '../../linediff/__tests__/fileComparison'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { AgentChangesService } from '../agentChangesService'

/** An edit of nginx.conf that can be undone, with `over` applied. */
export function agentChange(over: Partial<AgentChange> = {}): AgentChange {
  return {
    id: 1,
    at: Date.now(),
    undone: false,
    tool: 'edit',
    approval: 'user',
    hostId: 'web',
    hostName: 'web-1',
    user: 'deploy',
    path: '/etc/nginx/nginx.conf',
    created: false,
    beforeSize: 100,
    size: 101,
    batch: '',
    batchFolder: '',
    hasLines: true,
    added: 1,
    removed: 1,
    missing: '',
    canTurn: true,
    reach: 'connected',
    ...over,
  }
}

/**
 * Keeps `changes`. `found` is what a turn meets on the server until its version is given
 * back, and `error` makes every turn and deletion reject.
 */
export class FakeAgentChangesService implements AgentChangesService {
  error: Error | null = null
  listError: Error | null = null
  found: ChangedSince | null = null
  /** Files of a folder that somebody changed after the agent. */
  changedPaths: string[] = []
  comparison: FileComparison = fileComparison()
  readonly turns: [TurnDirection, number, string][] = []
  private readonly listeners = new Set<() => void>()

  constructor(public changes: AgentChange[] = []) {}

  async list(): Promise<AgentChange[]> {
    if (this.listError) throw this.listError
    return this.changes
  }

  async difference(): Promise<FileComparison> {
    return this.comparison
  }

  async turn(direction: TurnDirection, id: number, seen: string): Promise<ChangedSince | null> {
    this.turns.push([direction, id, seen])
    if (this.error) throw this.error
    if (this.found && this.found.version !== seen) return this.found
    this.change(
      this.changes.map((known) =>
        known.id === id ? { ...known, undone: direction === 'undo' } : known,
      ),
    )
    return null
  }

  /** Leaves the files whose paths are in `changedPaths` as they are. */
  async turnBatch(direction: TurnDirection, batch: string): Promise<BatchOutcome> {
    if (this.error) throw this.error
    const isTurned = (file: AgentChange) =>
      file.batch === batch && file.canTurn && !this.changedPaths.includes(file.path)
    const turned = this.changes.filter(isTurned).length
    this.change(
      this.changes.map((file) =>
        isTurned(file) ? { ...file, undone: direction === 'undo' } : file,
      ),
    )
    return { turned, changed: this.changedPaths, failed: [] }
  }

  async deleteAll(): Promise<void> {
    if (this.error) throw this.error
    this.change([])
  }

  onChanged(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Puts `changes` in the list, as the backend does when an agent changes a file. */
  change(changes: AgentChange[]): void {
    this.changes = changes
    for (const listener of [...this.listeners]) listener()
  }
}
