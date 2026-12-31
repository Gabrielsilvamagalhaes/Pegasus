import type {
  AttachedFile,
  AttachmentId,
  AttachmentOutcome,
  PastedFile,
} from '../../../types/chat/attachment'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { AttachmentService } from '../attachmentService'

/** An attached text file, overridable field by field. */
export function attachedFile(over: Partial<AttachedFile> = {}): AttachedFile {
  return { id: 'log', name: 'app.log', kind: 'text', size: 2048, preview: '', ...over }
}

/** An attached image. */
export function attachedImage(over: Partial<AttachedFile> = {}): AttachedFile {
  const preview = 'data:image/png;base64,iVBORw0KGgo='
  return attachedFile({ id: 'shot', name: 'disk.png', kind: 'image', preview, ...over })
}

/**
 * Answers every pick with `outcome`, and a paste with its files too. Set `error` to make
 * the next calls reject with it.
 */
export class FakeAttachmentService implements AttachmentService {
  error: Error | null = null
  outcome: AttachmentOutcome = { files: [], refusals: [] }
  /** What `copiedImages` finds in the clipboard. */
  images: File[] = []
  readonly calls: string[] = []
  readonly listeners = new Set<(dropId: string) => void>()

  async choose(held: readonly AttachmentId[]): Promise<AttachmentOutcome> {
    return this.answer(`choose [${held}]`)
  }

  async attachPasted(files: readonly PastedFile[], held: readonly AttachmentId[]) {
    const pasted = files.map(({ name, data }) => `${name}=${data}`)
    return this.answer(`paste ${pasted} [${held}]`)
  }

  async attachCopied(held: readonly AttachmentId[]) {
    return this.answer(`copied [${held}]`)
  }

  async copiedImages(): Promise<File[]> {
    return this.images
  }

  async attachDropped(dropId: string, held: readonly AttachmentId[]) {
    return this.answer(`drop ${dropId} [${held}]`)
  }

  onDropped(listener: (dropId: string) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async remove(id: AttachmentId): Promise<void> {
    this.calls.push(`remove ${id}`)
  }

  /** Plays the user who drops files on the chat. */
  drop(dropId: string): void {
    for (const listener of this.listeners) listener(dropId)
  }

  private answer(call: string): AttachmentOutcome {
    this.calls.push(call)
    if (this.error) throw this.error
    return this.outcome
  }
}
