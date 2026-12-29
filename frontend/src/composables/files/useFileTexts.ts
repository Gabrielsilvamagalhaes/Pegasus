import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { EditorBuffer, EditorKit } from '../../services/files/editorKit'
import type { FilesService } from '../../services/files/filesService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { FileVersion, OpenedText } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'
import type { TabId } from '../../types/tabs/tab'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What moves texts between the editor and the server. None of it rejects. */
export interface FileTexts {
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
}

interface Reach {
  service: FilesService
  sessionOf(file: OpenFile): TerminalSessionId
}

/** Runs one call at a time for a file and keeps why it failed. */
async function attempt(file: OpenFile, call: () => Promise<void>): Promise<void> {
  if (file.isBusy) return
  file.isBusy = true
  try {
    await call()
    file.trouble = null
  } catch (error) {
    file.trouble = readCallFailure(error)
  } finally {
    file.isBusy = false
  }
}

function fillBuffer(file: OpenFile, kit: EditorKit, { text, version }: OpenedText): void {
  if (file.buffer && file.version === version && !file.isChanged) return
  file.version = version
  if (file.buffer) file.buffer.load(text)
  else file.buffer = newBuffer(file, kit, text)
}

function newBuffer(file: OpenFile, kit: EditorKit, text: string): EditorBuffer {
  const buffer = kit.createBuffer(file.path, text)
  buffer.onChanged(() => {
    file.isChanged = buffer.isChanged()
  })
  return buffer
}

function textReader({ service, sessionOf }: Reach, loadKit: () => Promise<EditorKit>) {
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

async function sendText(file: OpenFile, send: SendText): Promise<void> {
  const sent = file.buffer?.toSave()
  if (!sent) return
  file.version = await send(sent.text)
  sent.saved()
}

function textWriter({
  service,
  sessionOf,
}: Reach): Pick<FileTexts, 'save' | 'saveOver' | 'saveAs'> {
  const saveAt = (file: OpenFile, version: FileVersion) =>
    attempt(file, () =>
      sendText(file, (text) => service.saveFile(sessionOf(file), file.path, text, version)),
    )
  return {
    save: (file) => saveAt(file, file.version),
    saveOver: (file) => saveAt(file, file.trouble?.params.version ?? file.version),
    // Why the file itself was not saved is still true when the copy fails too.
    saveAs: async (file, path) => {
      try {
        await sendText(file, (text) => service.saveNewFile(sessionOf(file), path, text))
      } catch (error) {
        return readCallFailure(error)
      }
      file.path = path
      file.trouble = null
      return null
    },
  }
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
  return {
    open: async (tabId, path) => {
      const file = files.add(tabId, path)
      if (!file.isChanged) await read(file, false)
    },
    refresh: async (tabId) => {
      const unchanged = files.filesOf(tabId).filter((file) => !file.isChanged)
      await Promise.all(unchanged.map((file) => read(file, false)))
    },
    loadTheirs: (file) => read(file, true),
    ...textWriter(reach),
  }
}
