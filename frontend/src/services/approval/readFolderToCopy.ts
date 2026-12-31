import type {
  FileLeftOut,
  FileToCopy,
  FolderToCopy,
  LeftOutReason,
  OverwrittenFile,
} from '../../types/transfer/folder'

/** A folder as Go sends it: a list without items may be null. */
export interface SentFolder {
  overwritten: OverwrittenFile[] | null
  created: FileToCopy[] | null
  newFolders: string[] | null
  unchanged: FileToCopy[] | null
  leftOut: (Omit<FileLeftOut, 'reason'> & { reason: string })[] | null
}

const reasons: readonly LeftOutReason[] = [
  'off_limits',
  'link',
  'special',
  'hard_links',
  'unreadable',
  'name',
]

/**
 * Reads what a request does to a folder. A reason that this version does not know reads as
 * a file that could not be read.
 *
 * @example const folder = readFolderToCopy(await bindings.ApprovalFolder(id))
 */
export function readFolderToCopy(sent: SentFolder): FolderToCopy {
  return {
    overwritten: sent.overwritten ?? [],
    created: sent.created ?? [],
    newFolders: sent.newFolders ?? [],
    unchanged: sent.unchanged ?? [],
    leftOut: (sent.leftOut ?? []).map(({ name, reason }) => ({
      name,
      reason: reasons.find((known) => known === reason) ?? 'unreadable',
    })),
  }
}
