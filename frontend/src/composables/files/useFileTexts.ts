import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { EditorKit } from '../../services/files/editorKit'
import type { FilesService } from '../../services/files/filesService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { FileVersion, OpenedText } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'
import type { TabId } from '../../types/tabs/tab'
import { fillBuffer, type TextReach } from './fileBuffers'
import { type RootTexts, rootTexts, savesAsRoot } from './rootTexts'
import { attempt } from './sudoCalls'

/**
 * What moves texts between the editor and the server. Where the user may not do it, sudo
 * does. None of it rejects but `readTheirs`.
 */
export interface FileTexts extends RootTexts {
  /** Puts a file in front. One without unsaved text is read again. */
  open(tabId: TabId, path: string): Promise<void>
  /** Reads the files of a tab again that have no unsaved text. */
  refresh(tabId: TabId): Promise<void>
  save(file: OpenFile): Promise<void>
  /** Saves over what changed on the server, which `trouble` told. */
  saveOver(file: OpenFile): Promise<void>
  /** Saves the text under a new path and goes on with that file, or returns why not. */
  saveAs(file: OpenFile, path: string): Promise<CallFailure | null>
  /** Puts the text of the server in the place of an unsaved one. */
  loadTheirs(file: OpenFile): Promise<void>
  /** Hands the text on the server to `use`, and leaves the one in the editor. */
  readTheirs(file: OpenFile, use: (theirs: OpenedText) => void): Promise<void>
}

function textReader({ service, sessionOf }: TextReach, loadKit: () => Promise<EditorKit>) {
  return (file: OpenFile, replacesUnsaved: boolean) =>
    attempt(file, async () => {
      const reading = service.openFile(sessionOf(file), file.path)
      const [opened, kit] = await Promise.all([reading, loadKit()])
      // The user may have typed since.
      if (file.isChanged && !replacesUnsaved) return
      fillBuffer(file, kit, opened)
    })
}

type SendText = (text: string) => Promise<FileVersion>

async function sendText(file: OpenFile, send: SendText, onSent = () => {}): Promise<void> {
  const sent = file.buffer?.toSave()
  if (!sent) return
  file.version = await send(sent.text)
  onSent()
  sent.saved()
}

/** A copy elsewhere is a file of the user, whatever the first one was. */
function moveToCopy(file: OpenFile, path: string): void {
  const ofUser = { lockedBy: '', isRoots: false, creation: null, question: null, done: null }
  Object.assign(file, { path, trouble: null, ...ofUser })
}

function textWriter(
  { service, sessionOf }: TextReach,
  saveAsRoot: RootTexts['saveAsRoot'],
): Pick<FileTexts, 'save' | 'saveOver' | 'saveAs'> {
  const saveAsUser = async (file: OpenFile, version: FileVersion) => {
    const send: SendText = (text) => service.saveFile(sessionOf(file), file.path, text, version)
    await attempt(file, () => sendText(file, send))
    if (file.trouble?.code !== 'files.not_writable') return
    // Now it is known, so the next save goes by sudo.
    file.lockedBy = file.trouble.params.owner ?? ''
  }
  const saveAt = (file: OpenFile, version: FileVersion) =>
    savesAsRoot(file) ? saveAsRoot(file, version) : saveAsUser(file, version)
  return {
    save: (file) => saveAt(file, file.version),
    saveOver: (file) => saveAt(file, file.trouble?.params.version ?? file.version),
    // Why the file itself was not saved is still true when the copy fails too.
    saveAs: async (file, path) => {
      const send: SendText = (text) => service.saveNewFile(sessionOf(file), path, text)
      try {
        await sendText(file, send, () => moveToCopy(file, path))
        return null
      } catch (error) {
        return readCallFailure(error)
      }
    },
  }
}

/** Reading these again would take sudo, or find nothing. */
function staysAsItIs(file: OpenFile): boolean {
  return file.isChanged || file.isRoots || file.creation !== null
}

/**
 * Opens and saves the files in the editor. A text stays in the editor until the server
 * has it, whatever goes wrong.
 *
 * @example const texts = useFileTexts(service, loadKit); await texts.open(tab.tabId, path)
 */
export function useFileTexts(service: FilesService, loadKit: () => Promise<EditorKit>): FileTexts {
  const files = useOpenFilesStore()
  const tabs = useTabStore()
  // Read at each call: a reconnection puts another session in the tab.
  const sessionOf = ({ tabId }: OpenFile) =>
    tabs.tabs.find((tab) => tab.tabId === tabId)?.sessionId ?? ''
  const reach = { service, sessionOf }
  const read = textReader(reach, loadKit)
  const byRoot = rootTexts(reach, loadKit)
  return {
    open: async (tabId, path) => {
      const file = files.add(tabId, path)
      if (!staysAsItIs(file)) await read(file, false)
    },
    refresh: async (tabId) => {
      const readable = files.filesOf(tabId).filter((file) => !staysAsItIs(file))
      await Promise.all(readable.map((file) => read(file, false)))
    },
    loadTheirs: (file) => (file.isRoots ? byRoot.openAsRoot(file) : read(file, true)),
    readTheirs: async (file, use) => {
      if (file.isRoots) await byRoot.readTheirsAsRoot(file, use)
      else use(await service.openFile(sessionOf(file), file.path))
    },
    ...byRoot,
    ...textWriter(reach, byRoot.saveAsRoot),
  }
}
