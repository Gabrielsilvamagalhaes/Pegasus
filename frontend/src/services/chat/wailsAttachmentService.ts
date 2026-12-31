import {
  type AttachedFile,
  type AttachmentId,
  type AttachmentOutcome,
  type AttachmentRefusal,
  attachmentKinds,
  type ChatAttachment,
  type PastedFile,
  refusalReasons,
} from '../../types/chat/attachment'
import type { AttachmentService } from './attachmentService'

/** As the backend sends them: the generated types are wider than ours. */
export type SentAttachment = Omit<ChatAttachment, 'kind'> & { kind: string }
export type SentAttachmentOutcome = {
  files: (SentAttachment & Pick<AttachedFile, 'preview'>)[] | null
  refusals: (Omit<AttachmentRefusal, 'reason'> & { reason: string })[] | null
}

/** The functions Wails generates for AttachmentService in internal/app. */
export interface AttachmentBindings {
  ChooseAttachments(held: AttachmentId[]): PromiseLike<SentAttachmentOutcome>
  AttachPasted(files: PastedFile[], held: AttachmentId[]): PromiseLike<SentAttachmentOutcome>
  AttachCopied(held: AttachmentId[]): PromiseLike<SentAttachmentOutcome>
  AttachDropped(dropId: string, held: AttachmentId[]): PromiseLike<SentAttachmentOutcome>
  RemoveAttachment(id: AttachmentId): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface AttachmentEventSource {
  On(name: 'chat:files-dropped', listener: (event: { data: string }) => void): () => void
}

/**
 * Reads a file as the backend sends it. A kind this version does not know shows as text.
 *
 * @example (sent.attachments ?? []).map(readAttachment)
 */
export function readAttachment<Sent extends SentAttachment>(sent: Sent) {
  return { ...sent, kind: attachmentKinds.find((kind) => kind === sent.kind) ?? 'text' }
}

function readOutcome({ files, refusals }: SentAttachmentOutcome): AttachmentOutcome {
  return {
    files: (files ?? []).map(readAttachment),
    refusals: (refusals ?? []).map((refusal) => ({
      ...refusal,
      reason: refusalReasons.find((reason) => reason === refusal.reason) ?? 'unusable',
    })),
  }
}

/** The part of the clipboard of the browser this service uses. */
export type ImageClipboard = Pick<Clipboard, 'read'>

/** A clipboard that cannot be read has no images: the user sees that nothing was pasted. */
async function imagesIn(clipboard: ImageClipboard | undefined): Promise<File[]> {
  const images: File[] = []
  for (const item of (await clipboard?.read().catch(() => [])) ?? []) {
    // The same image can be there in several formats.
    const type = item.types.find((each) => each.startsWith('image/'))
    if (type) images.push(new File([await item.getType(type)], '', { type }))
  }
  return images
}

/**
 * Creates the AttachmentService that talks to the Go backend. `clipboard` is missing where
 * the page is not trusted with one.
 *
 * @example createWailsAttachmentService(attachmentBindings, Events, navigator.clipboard)
 */
export function createWailsAttachmentService(
  bindings: AttachmentBindings,
  events: AttachmentEventSource,
  clipboard?: ImageClipboard,
): AttachmentService {
  return {
    choose: async (held) => readOutcome(await bindings.ChooseAttachments([...held])),
    attachPasted: async (files, held) =>
      readOutcome(await bindings.AttachPasted([...files], [...held])),
    attachCopied: async (held) => readOutcome(await bindings.AttachCopied([...held])),
    copiedImages: () => imagesIn(clipboard),
    attachDropped: async (dropId, held) =>
      readOutcome(await bindings.AttachDropped(dropId, [...held])),
    onDropped: (listener) => events.On('chat:files-dropped', ({ data }) => listener(data)),
    remove: async (id) => bindings.RemoveAttachment(id),
  }
}
