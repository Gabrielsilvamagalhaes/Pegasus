/** Identifies an attached file while the window lives. The backend creates it. */
export type AttachmentId = string

/** How the agent reads a file. Kind in internal/attachment. */
export const attachmentKinds = ['image', 'pdf', 'text'] as const
export type AttachmentKind = (typeof attachmentKinds)[number]

/** What is known of a file the user gave the agent. The backend keeps no more than this. */
export interface ChatAttachment {
  id: AttachmentId
  name: string
  kind: AttachmentKind
  /** In bytes. */
  size: number
}

/** A file of a message that is not sent yet. */
export interface AttachedFile extends ChatAttachment {
  /** The image as a data URL, or empty for another kind. */
  preview: string
}

/** Why a file is not attached. Each has a text under `attachments.refusals`. */
export const refusalReasons = [
  'secret',
  'kind',
  'text_too_large',
  'too_large',
  'empty',
  'too_many',
  'total_too_large',
  'unusable',
] as const
export type AttachmentRefusalReason = (typeof refusalReasons)[number]

/** A file the message did not get. */
export interface AttachmentRefusal {
  name: string
  reason: AttachmentRefusalReason
  /** In bytes, and 0 when the size is not the reason. */
  size: number
}

/** What became of the files the user picked. */
export interface AttachmentOutcome {
  files: readonly AttachedFile[]
  refusals: readonly AttachmentRefusal[]
}

/** A file of the clipboard. */
export interface PastedFile {
  name: string
  /** In base64. */
  data: string
}
