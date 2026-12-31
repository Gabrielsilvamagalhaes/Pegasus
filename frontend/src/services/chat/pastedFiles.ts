import type { AttachmentRefusal, PastedFile } from '../../types/chat/attachment'

/** The most a file can have, as MaxBytes in internal/attachment: more is not read at all. */
const mostBytes = 20 * 1024 * 1024

/** What a paste is for the chat. */
export type PasteContent = 'files' | 'copiedFiles' | 'images' | 'text'

/**
 * Tells what to attach of a paste. WebKitGTK gives a page no files (seen in 2.52): it names
 * a list of files that comes without its content, and says nothing of an image. A cell of a
 * spreadsheet comes as text, as HTML and as a picture of itself, and is meant as text.
 *
 * @example if (pasteContent(event.clipboardData) === 'files') attach(event)
 */
export function pasteContent(clipboard: DataTransfer | null): PasteContent {
  if (!clipboard) return 'text'
  const has = (type: string) => clipboard.getData(type).trim() !== ''
  if (clipboard.files.length) return has('text/plain') && has('text/html') ? 'text' : 'files'
  if (has('text/plain')) return 'text'
  const isHidden = clipboard.types.includes('text/uri-list') && !has('text/uri-list')
  return isHidden ? 'copiedFiles' : 'images'
}

/** What of a paste goes to the backend, and what is too large for that. */
export interface ReadPaste {
  files: PastedFile[]
  refusals: AttachmentRefusal[]
}

/** The browser names an image that is no file after its type. */
const isNameless = ({ name, type }: File) =>
  type.startsWith('image/') && (name === '' || /^image\.\w+$/.test(name))

function readBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    // "data:image/png;base64," comes before the content.
    reader.onload = () => resolve(String(reader.result).replace(/^[^,]*,/, ''))
    reader.onerror = () => reject(reader.error ?? new Error('unreadable file in the clipboard'))
    reader.readAsDataURL(file)
  })
}

/**
 * Reads the files of a paste. An image without a name of its own gets `imageName`.
 *
 * @example const { files, refusals } = await readPaste(pasted, 'Pasted image')
 */
export async function readPaste(pasted: readonly File[], imageName: string): Promise<ReadPaste> {
  const read: ReadPaste = { files: [], refusals: [] }
  for (const file of pasted) {
    const name = isNameless(file) ? imageName : file.name
    if (file.size > mostBytes) {
      read.refusals.push({ name, reason: 'too_large', size: file.size })
      continue
    }
    try {
      read.files.push({ name, data: await readBase64(file) })
    } catch {
      read.refusals.push({ name, reason: 'unusable', size: 0 })
    }
  }
  return read
}
