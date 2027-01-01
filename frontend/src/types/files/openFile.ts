import type { CallFailure } from '../../services/callFailure'
import type { EditorBuffer } from '../../services/files/editorKit'
import type { TabId } from '../tabs/tab'
import type { FileVersion } from './files'

/** A file in the editor of a tab. It belongs to the tab, so it outlives the session. */
export interface OpenFile {
  readonly id: string
  readonly tabId: TabId
  path: string
  /** Null until the text is read, and when it cannot be. */
  buffer: EditorBuffer | null
  /** What the buffer was read from or saved as. */
  version: FileVersion
  /** Whether the server does not have what is in the buffer. */
  isChanged: boolean
  /** It is being read or saved. */
  isBusy: boolean
  /** Why it was not read or saved the last time. */
  trouble: CallFailure | null
  /** The owner of a file that only root can write for the user, empty for any other. */
  lockedBy: string
  /** It was read by sudo, because the user may not read it. */
  isRoots: boolean
  /** The folder it is created in by sudo with the first save. Null once it is there. */
  creation: FileCreation | null
  /** What waits for the sudo password of the user. */
  question: SudoQuestion | null
  /** What sudo did last, until the next save. */
  done: SudoDone | null
}

/** A save by sudo that went well. */
export interface SudoDone {
  /** Set when the file was not there before. */
  creation: FileCreation | null
}

/** A file that the server does not have yet, in a folder that is closed to the user. */
export interface FileCreation {
  folder: string
  /** Who owns the folder, empty when that is unknown. */
  owner: string
}

/** A call that sudo wants a password for. */
export interface SudoQuestion {
  kind: 'open' | 'save' | 'create' | 'folder'
  /** sudo did not take the last password. */
  isRefused: boolean
  /** Makes the call again. The password is in no state, only on its way. */
  send(password: string): Promise<void>
}
