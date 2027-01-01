import { noFile } from '../../types/files/files'
import type { OpenFile } from '../../types/files/openFile'

/** What went wrong with an open file, as far as it decides what the user can do. */
export type FileTroubleKind =
  | 'changed'
  | 'deleted'
  /** The user may not write it, and maybe root may. */
  | 'notWritable'
  /** The user may not read it, and maybe root may. */
  | 'closed'
  /** The user may not use sudo. The first is without a text. */
  | 'sudoOpensNothing'
  | 'sudoSavesNothing'
  | 'sudoersMistake'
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
  | 'openAsRoot'
  | 'saveAsRoot'
  | 'goToLine'

/**
 * The buttons of each kind.
 *
 * @example troubleActions[troubleKindOf(file)] // ['difference', 'theirs', 'mine']
 */
export const troubleActions: Record<FileTroubleKind, readonly FileTroubleAction[]> = {
  changed: ['difference', 'theirs', 'mine'],
  deleted: ['again', 'copyElsewhere', 'copyText'],
  notWritable: ['saveAsRoot', 'copyElsewhere', 'copyText'],
  closed: ['openAsRoot'],
  sudoOpensNothing: [],
  sudoSavesNothing: ['copyElsewhere', 'copyText'],
  sudoersMistake: ['goToLine'],
  notText: ['download'],
  tooLarge: ['download'],
  notOpened: ['retry'],
  notRead: ['retry'],
  notSaved: ['retrySave', 'copyElsewhere', 'copyText'],
}

/** The buttons for the way that the user most likely wants to go. */
export const mainActions: readonly FileTroubleAction[] = ['openAsRoot', 'saveAsRoot', 'goToLine']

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
  return unsavedKinds[trouble.code] ?? (isChanged ? 'notSaved' : 'notRead')
}

const unreadKinds: Partial<Record<string, FileTroubleKind>> = {
  'files.not_text': 'notText',
  'files.too_large': 'tooLarge',
  'files.no_permission': 'closed',
  'files.sudo_not_allowed': 'sudoOpensNothing',
}

const unsavedKinds: Partial<Record<string, FileTroubleKind>> = {
  'files.not_writable': 'notWritable',
  'files.sudo_not_allowed': 'sudoSavesNothing',
  'files.sudoers_mistake': 'sudoersMistake',
}
