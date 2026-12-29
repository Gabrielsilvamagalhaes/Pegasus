import { noFile } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'

/** What went wrong with an open file, as far as it decides what the user can do. */
export type FileTroubleKind =
  | 'changed'
  | 'deleted'
  | 'notWritable'
  | 'notText'
  | 'tooLarge'
  /** Without a text, for any other reason. */
  | 'notOpened'
  /** With the text from before, which has no change of the user. */
  | 'notRead'
  /** With a text of the user, for any other reason. */
  | 'notSaved'

/** What the user can do about it, in the order of the buttons. */
export type FileTroubleAction =
  | 'difference'
  | 'theirs'
  | 'mine'
  | 'again'
  | 'copyElsewhere'
  | 'copyText'
  | 'download'
  | 'retry'
  | 'retrySave'

/**
 * The buttons of each kind.
 *
 * @example troubleActions[troubleKindOf(file)] // ['difference', 'theirs', 'mine']
 */
export const troubleActions: Record<FileTroubleKind, readonly FileTroubleAction[]> = {
  changed: ['difference', 'theirs', 'mine'],
  deleted: ['again', 'copyElsewhere', 'copyText'],
  notWritable: ['copyElsewhere', 'copyText'],
  notText: ['download'],
  tooLarge: ['download'],
  notOpened: ['retry'],
  notRead: ['retry'],
  notSaved: ['retrySave', 'copyElsewhere', 'copyText'],
}

/**
 * Sorts the trouble of a file. Null without one.
 *
 * @example const kind = troubleKindOf(file)
 */
export function troubleKindOf({ buffer, isChanged, trouble }: OpenFile): FileTroubleKind | null {
  if (!trouble) return null
  if (!buffer) return unreadKinds[trouble.code] ?? 'notOpened'
  if (trouble.code === 'files.changed') {
    return trouble.params.version === noFile ? 'deleted' : 'changed'
  }
  if (trouble.code === 'files.not_writable') return 'notWritable'
  return isChanged ? 'notSaved' : 'notRead'
}

const unreadKinds: Partial<Record<string, FileTroubleKind>> = {
  'files.not_text': 'notText',
  'files.too_large': 'tooLarge',
}
