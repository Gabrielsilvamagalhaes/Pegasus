import type { EditorKit } from '../../services/files/editorKit'
import { folderOf } from '../../services/files/filePath'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { type FileVersion, noFile, type OpenedText } from '../../types/files/files'
import type { FileCreation, OpenFile } from '../../types/files/openFile'
import type { TabId } from '../../types/tabs/tab'
import { fillBuffer, newBuffer, type TextReach } from './fileBuffers'
import { attemptAsRoot } from './sudoCalls'

/** What needs sudo to move texts between the editor and the server. None of it rejects. */
export interface RootTexts {
  /** Reads a file that is closed to the user. */
  openAsRoot(file: OpenFile): Promise<void>
  /** Saves over `version`, or creates the file where it is a new one. */
  saveAsRoot(file: OpenFile, version: FileVersion): Promise<void>
  /** Hands the text on the server to `use`, and leaves the one in the editor. */
  readTheirsAsRoot(file: OpenFile, use: (theirs: OpenedText) => void): Promise<void>
  /** Opens a new file that the first save creates in a folder closed to the user. */
  startNew(tabId: TabId, path: string, creation: FileCreation): Promise<void>
}

/**
 * Whether saving the file takes sudo.
 *
 * @example if (savesAsRoot(file)) await texts.saveAsRoot(file, file.version)
 */
export function savesAsRoot(file: OpenFile): boolean {
  return file.isRoots || file.creation !== null || file.lockedBy !== ''
}

function textSaver({ service, sessionOf }: TextReach): RootTexts['saveAsRoot'] {
  return (file, version) => {
    file.done = null
    return attemptAsRoot(file, file.creation ? 'create' : 'save', async (password) => {
      const sent = file.buffer?.toSave()
      if (!sent) return
      const { creation, path } = file
      const session = sessionOf(file)
      file.version = creation
        ? await service.saveNewFileAsRoot(session, path, sent.text, password)
        : await service.saveFileAsRoot(session, path, sent.text, version, password)
      // What was deleted meanwhile is a new file of root too.
      const isNew = creation !== null || version === noFile
      file.done = { creation: creation ?? (isNew ? { folder: folderOf(path), owner: '' } : null) }
      if (isNew) file.lockedBy = 'root'
      file.creation = null
      file.trouble = null
      sent.saved()
    })
  }
}

/**
 * Opens and saves the files that are closed to the user of the session.
 *
 * @example const { openAsRoot } = rootTexts(reach, loadKit); await openAsRoot(file)
 */
export function rootTexts(reach: TextReach, loadKit: () => Promise<EditorKit>): RootTexts {
  const { service, sessionOf } = reach
  const files = useOpenFilesStore()
  const readAs = (file: OpenFile, password: string) =>
    service.openFileAsRoot(sessionOf(file), file.path, password)
  return {
    openAsRoot: (file) =>
      attemptAsRoot(file, 'open', async (password) => {
        const [opened, kit] = await Promise.all([readAs(file, password), loadKit()])
        file.isRoots = true
        fillBuffer(file, kit, opened)
        file.trouble = null
      }),
    saveAsRoot: textSaver(reach),
    readTheirsAsRoot: (file, use) =>
      attemptAsRoot(file, 'open', async (password) => use(await readAs(file, password))),
    startNew: async (tabId, path, creation) => {
      const file = files.add(tabId, path)
      if (file.buffer) return
      // Before anything is awaited: the file must not be read meanwhile.
      file.creation = creation
      file.trouble = null
      const kit = await loadKit()
      file.buffer = newBuffer(file, kit, '')
      file.isChanged = true
    },
  }
}
