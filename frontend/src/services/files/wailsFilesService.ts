import {
  copyStates,
  type FileCopy,
  type FileEntry,
  type FolderListing,
  type OpenedText,
  type UploadOffer,
} from '../../types/files/files'
import type { CallFailure } from '../callFailure'
import type { FilesService } from './filesService'

/** As the backend sends it: the generated types are wider than those of the interface. */
type SentListing = Omit<FolderListing, 'entries'> & {
  entries: (Omit<FileEntry, 'kind'> & { kind: string })[] | null
}

type SentOffer = Omit<UploadOffer, 'names' | 'taken'> & {
  names: string[] | null
  taken: string[] | null
}

/** The payload of `files:copy-changed`. */
export interface SentCopyChange {
  copy: Omit<FileCopy, 'direction' | 'state' | 'failure'> & { direction: string; state: string }
  failure:
    | (Omit<CallFailure, 'params'> & { params?: Record<string, string | undefined> | null })
    | null
}

/** A call whose context in the backend ends with `cancel`. */
interface StoppableCall extends PromiseLike<void> {
  cancel(): unknown
}

/** The functions Wails generates for FilesService in internal/app. */
export interface FilesBindings {
  ListFolder(id: string, path: string): PromiseLike<SentListing>
  OpenFile(id: string, path: string): PromiseLike<OpenedText>
  SaveFile(id: string, path: string, text: string, expected: string): PromiseLike<string>
  SaveNewFile(id: string, path: string, text: string): PromiseLike<string>
  ListFolderAsRoot(id: string, path: string, password: string): PromiseLike<SentListing>
  OpenFileAsRoot(id: string, path: string, password: string): PromiseLike<OpenedText>
  SaveFileAsRoot(
    id: string,
    path: string,
    text: string,
    expected: string,
    password: string,
  ): PromiseLike<string>
  SaveNewFileAsRoot(id: string, path: string, text: string, password: string): PromiseLike<string>
  CreateFile(id: string, folder: string, name: string): PromiseLike<string>
  CreateFolder(id: string, folder: string, name: string): PromiseLike<string>
  RenameEntry(id: string, path: string, name: string): PromiseLike<string>
  DeleteEntry(id: string, path: string, withContent: boolean): StoppableCall
  DownloadFile(id: string, path: string): PromiseLike<void>
  ChooseUploads(id: string, folder: string): PromiseLike<SentOffer>
  StartUpload(offerId: string, replaces: boolean): PromiseLike<void>
  DropUpload(offerId: string): PromiseLike<void>
  CancelCopy(copyId: string): PromiseLike<void>
  GoToFolder(id: string, folder: string): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface FilesEventSource {
  On(name: 'files:copy-changed', listener: (event: { data: SentCopyChange }) => void): () => void
}

function readKind(kind: string): FileEntry['kind'] {
  return kind === 'folder' || kind === 'file' ? kind : 'other'
}

function readListing(sent: SentListing): FolderListing {
  const entries = (sent.entries ?? []).map((entry) => ({ ...entry, kind: readKind(entry.kind) }))
  return { ...sent, entries }
}

function readFailure(sent: SentCopyChange['failure']): CallFailure | null {
  if (!sent) return null
  const params = Object.entries(sent.params ?? {}).map(([name, value]) => [name, value ?? ''])
  return { code: sent.code, detail: sent.detail, params: Object.fromEntries(params) }
}

function readCopy({ copy, failure }: SentCopyChange): FileCopy {
  return {
    ...copy,
    direction: copy.direction === 'upload' ? 'upload' : 'download',
    state: copyStates.find((known) => known === copy.state) ?? 'running',
    failure: readFailure(failure),
  }
}

async function untilStopped(call: StoppableCall, signal: AbortSignal): Promise<void> {
  signal.addEventListener('abort', () => void call.cancel(), { once: true })
  await call
}

/**
 * Creates the FilesService that talks to the Go backend.
 *
 * @example createWailsFilesService(filesBindings, Events)
 */
export function createWailsFilesService(
  bindings: FilesBindings,
  events: FilesEventSource,
): FilesService {
  return {
    listFolder: async (id, path) => readListing(await bindings.ListFolder(id, path)),
    openFile: async (id, path) => bindings.OpenFile(id, path),
    saveFile: async (id, path, text, expected) => bindings.SaveFile(id, path, text, expected),
    saveNewFile: async (id, path, text) => bindings.SaveNewFile(id, path, text),
    listFolderAsRoot: async (id, path, password) =>
      readListing(await bindings.ListFolderAsRoot(id, path, password)),
    openFileAsRoot: async (id, path, password) => bindings.OpenFileAsRoot(id, path, password),
    saveFileAsRoot: async (id, path, text, expected, password) =>
      bindings.SaveFileAsRoot(id, path, text, expected, password),
    saveNewFileAsRoot: async (id, path, text, password) =>
      bindings.SaveNewFileAsRoot(id, path, text, password),
    createFile: async (id, folder, name) => bindings.CreateFile(id, folder, name),
    createFolder: async (id, folder, name) => bindings.CreateFolder(id, folder, name),
    renameEntry: async (id, path, name) => bindings.RenameEntry(id, path, name),
    deleteEntry: async (id, path, withContent, signal) =>
      untilStopped(bindings.DeleteEntry(id, path, withContent), signal),
    downloadFile: async (id, path) => bindings.DownloadFile(id, path),
    chooseUploads: async (id, folder) => {
      const sent = await bindings.ChooseUploads(id, folder)
      return { id: sent.id, names: sent.names ?? [], taken: sent.taken ?? [] }
    },
    startUpload: async (offerId, replaces) => bindings.StartUpload(offerId, replaces),
    dropUpload: async (offerId) => bindings.DropUpload(offerId),
    cancelCopy: async (copyId) => bindings.CancelCopy(copyId),
    onCopyChanged: (listener) =>
      events.On('files:copy-changed', ({ data }) => listener(readCopy(data))),
    goToFolder: async (id, folder) => bindings.GoToFolder(id, folder),
  }
}
