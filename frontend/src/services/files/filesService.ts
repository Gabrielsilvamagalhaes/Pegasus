import type { InjectionKey } from 'vue'
import type {
  FileCopy,
  FileVersion,
  FolderListing,
  OpenedText,
  UploadOffer,
} from '../../types/files/files'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * The files on the server of a session. Paths go to the backend as it sent them, never
 * as they are shown. Every call rejects with an error `readCallFailure` understands.
 */
export interface FilesService {
  /** Reads a folder, the home folder of the user when `path` is empty. */
  listFolder(id: TerminalSessionId, path: string): Promise<FolderListing>
  openFile(id: TerminalSessionId, path: string): Promise<OpenedText>
  /** Rejects with `files.changed` unless the file still is the version `expected`. */
  saveFile(
    id: TerminalSessionId,
    path: string,
    text: string,
    expected: FileVersion,
  ): Promise<FileVersion>
  /** Rejects with `files.exists` when something has the path. */
  saveNewFile(id: TerminalSessionId, path: string, text: string): Promise<FileVersion>
  /**
   * The same four by sudo. `password` is what the user typed, and empty to try the saved
   * one or none. They reject with `files.sudo_password_needed` when the user has to type
   * it, and with `files.sudo_refused` when it was wrong. Pass it on and never keep it.
   */
  listFolderAsRoot(id: TerminalSessionId, path: string, password: string): Promise<FolderListing>
  openFileAsRoot(id: TerminalSessionId, path: string, password: string): Promise<OpenedText>
  saveFileAsRoot(
    id: TerminalSessionId,
    path: string,
    text: string,
    expected: FileVersion,
    password: string,
  ): Promise<FileVersion>
  saveNewFileAsRoot(
    id: TerminalSessionId,
    path: string,
    text: string,
    password: string,
  ): Promise<FileVersion>
  /**
   * The three that name an entry resolve to its path. A new one may have folders in its
   * name, as "conf.d/a.conf" does, and those that are missing are created.
   */
  createFile(id: TerminalSessionId, folder: string, name: string): Promise<string>
  createFolder(id: TerminalSessionId, folder: string, name: string): Promise<string>
  renameEntry(id: TerminalSessionId, path: string, name: string): Promise<string>
  /**
   * Rejects with `files.not_empty` for a folder with a content, unless `withContent`.
   * `signal` stops a deletion that takes long, which does not bring back what is gone.
   */
  deleteEntry(
    id: TerminalSessionId,
    path: string,
    withContent: boolean,
    signal: AbortSignal,
  ): Promise<void>
  /** Asks where to save the file, and starts to copy it there. */
  downloadFile(id: TerminalSessionId, path: string): Promise<void>
  /** Asks which files to upload. Nothing is copied before `startUpload`. */
  chooseUploads(id: TerminalSessionId, folder: string): Promise<UploadOffer>
  /** Leaves out the names that are taken, unless `replaces`. */
  startUpload(offerId: string, replaces: boolean): Promise<void>
  dropUpload(offerId: string): Promise<void>
  cancelCopy(copyId: string): Promise<void>
  onCopyChanged(listener: (copy: FileCopy) => void): Unsubscribe
  /**
   * Types a `cd` in the terminal of the user. Rejects with `files.not_at_prompt`, and the
   * command in the params, when the shell does not wait at an empty prompt of theirs.
   */
  goToFolder(id: TerminalSessionId, folder: string): Promise<void>
}

/**
 * Injects the files service.
 *
 * @example const service = inject(filesServiceKey, null)
 */
export const filesServiceKey: InjectionKey<FilesService> = Symbol('FilesService')
