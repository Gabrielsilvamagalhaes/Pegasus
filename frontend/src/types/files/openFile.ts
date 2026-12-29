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
}
