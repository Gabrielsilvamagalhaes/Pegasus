import type { EditorBuffer, EditorKit } from '../../services/files/editorKit'
import type { FilesService } from '../../services/files/filesService'
import type { OpenedText } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What texts are moved with. `sessionOf` is asked at each call, as a tab can reconnect. */
export interface TextReach {
  service: FilesService
  sessionOf(file: OpenFile): TerminalSessionId
}

/**
 * Puts a text of the server in the editor, unless it is the one that is there.
 *
 * @example fillBuffer(file, kit, await service.openFile(sessionId, file.path))
 */
export function fillBuffer(file: OpenFile, kit: EditorKit, opened: OpenedText): void {
  file.lockedBy = opened.lockedBy
  if (file.buffer && file.version === opened.version && !file.isChanged) return
  file.version = opened.version
  file.done = null
  if (file.buffer) file.buffer.load(opened.text)
  else file.buffer = newBuffer(file, kit, opened.text)
}

/**
 * Creates the text of a file, which tells the file whether the server has it.
 *
 * @example file.buffer = newBuffer(file, kit, '')
 */
export function newBuffer(file: OpenFile, kit: EditorKit, text: string): EditorBuffer {
  const buffer = kit.createBuffer(file.path, text)
  buffer.onChanged(() => {
    // A file that is not created yet is unsaved also when it is empty.
    file.isChanged = file.creation !== null || buffer.isChanged()
  })
  return buffer
}
