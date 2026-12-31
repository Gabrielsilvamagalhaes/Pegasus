import type { FolderCopy } from '../../../types/foldercopy/folderCopy'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { FolderCopyService } from '../folderCopyService'

/** An upload with 14 of 35 files in place, with `over` applied. */
export function folderCopy(over: Partial<FolderCopy> = {}): FolderCopy {
  return {
    id: 'copy',
    sessionId: 'web',
    direction: 'upload',
    hostName: 'web-1',
    folder: '/srv/public',
    files: 35,
    doneFiles: 14,
    bytes: 4 * 1024 * 1024,
    doneBytes: 2 * 1024 * 1024,
    leftOut: 0,
    state: 'copying',
    current: 'assets/app.css',
    isUnsure: false,
    ...over,
  }
}

/** Keeps `copies`. A copy that is stopped ends at once. */
export class FakeFolderCopyService implements FolderCopyService {
  error: Error | null = null
  private readonly listeners = new Set<() => void>()

  constructor(public copies: FolderCopy[] = []) {}

  async list(): Promise<FolderCopy[]> {
    return this.copies
  }

  async stop(id: string): Promise<void> {
    if (this.error) throw this.error
    this.change(
      this.copies.map((copy) => (copy.id === id ? { ...copy, state: 'stopped' as const } : copy)),
    )
  }

  async close(id: string): Promise<void> {
    this.change(this.copies.filter((copy) => copy.id !== id))
  }

  onChanged(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Puts `copies` in the list, as the backend does while an agent copies. */
  change(copies: FolderCopy[]): void {
    this.copies = copies
    for (const listener of [...this.listeners]) listener()
  }
}
