import type { InjectionKey } from 'vue'
import type { FolderCopy } from '../../types/foldercopy/folderCopy'
import type { Unsubscribe } from '../terminal/terminalService'

/** The folders that agents copy, and the way to stop them. */
export interface FolderCopyService {
  /** Those that go on and those that ended and were not closed, the oldest first. */
  list(): Promise<FolderCopy[]>
  /** Ends a copy. The files in place stay, and the agent is told. */
  stop(id: string): Promise<void>
  /** Forgets a copy that ended. */
  close(id: string): Promise<void>
  /** Told whenever `list` is to be read again, some times a second during a copy. */
  onChanged(listener: () => void): Unsubscribe
}

/**
 * Injects the folder copy service.
 *
 * @example const service = inject(folderCopyServiceKey, null)
 */
export const folderCopyServiceKey: InjectionKey<FolderCopyService> = Symbol('FolderCopyService')
