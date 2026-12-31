import type { FolderCopy, FolderCopyState } from '../../types/foldercopy/folderCopy'
import type { FolderCopyService } from './folderCopyService'

/** A copy as the backend sends it: the generated types are wider than `FolderCopy`. */
export type SentFolderCopy = Omit<FolderCopy, 'direction' | 'state'> &
  Record<'direction' | 'state', string>

/** The functions Wails generates for FolderCopyService in internal/app. */
export interface FolderCopyBindings {
  ListFolderCopies(): PromiseLike<SentFolderCopy[] | null>
  StopFolderCopy(id: string): PromiseLike<void>
  CloseFolderCopy(id: string): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface FolderCopyEventSource {
  On(name: 'foldercopies:changed', listener: () => void): () => void
}

const states: readonly FolderCopyState[] = ['copying', 'copied', 'stopped', 'cut_off', 'changed']

function readCopy(sent: SentFolderCopy): FolderCopy {
  return {
    ...sent,
    direction: sent.direction === 'download' ? 'download' : 'upload',
    state: states.find((known) => known === sent.state) ?? 'failed',
  }
}

/**
 * Creates the FolderCopyService that talks to the Go backend.
 *
 * @example createWailsFolderCopyService(folderCopyBindings, Events)
 */
export function createWailsFolderCopyService(
  bindings: FolderCopyBindings,
  events: FolderCopyEventSource,
): FolderCopyService {
  return {
    list: async () => ((await bindings.ListFolderCopies()) ?? []).map(readCopy),
    stop: async (id) => bindings.StopFolderCopy(id),
    close: async (id) => bindings.CloseFolderCopy(id),
    onChanged: (listener) => events.On('foldercopies:changed', () => listener()),
  }
}
