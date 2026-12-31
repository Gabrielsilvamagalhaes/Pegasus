import type { InjectionKey } from 'vue'
import type { AttachmentId, AttachmentOutcome, PastedFile } from '../../types/chat/attachment'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Attaches files of this computer to a message of the chat. `held` are the files the
 * message has already: there is a limit for all of them. Every call rejects with an error
 * that `readCallFailure` understands.
 */
export interface AttachmentService {
  /** Asks the user in a dialog of the system. */
  choose(held: readonly AttachmentId[]): Promise<AttachmentOutcome>
  attachPasted(
    files: readonly PastedFile[],
    held: readonly AttachmentId[],
  ): Promise<AttachmentOutcome>
  /** Attaches the files that were copied in a file manager, which the page cannot read. */
  attachCopied(held: readonly AttachmentId[]): Promise<AttachmentOutcome>
  /** The images in the clipboard. Call it while a paste is handled: only then it may read. */
  copiedImages(): Promise<File[]>
  /** Attaches the files of a drop that `onDropped` told of. */
  attachDropped(dropId: string, held: readonly AttachmentId[]): Promise<AttachmentOutcome>
  /** Tells that the user dropped files on the chat. */
  onDropped(listener: (dropId: string) => void): Unsubscribe
  /** Forgets a file that is not to be sent. */
  remove(id: AttachmentId): Promise<void>
}

/**
 * Injects the service of the attached files.
 *
 * @example const service = inject(attachmentServiceKey, null)
 */
export const attachmentServiceKey: InjectionKey<AttachmentService> = Symbol('AttachmentService')
