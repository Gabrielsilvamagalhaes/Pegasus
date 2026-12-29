import type { FileEntry } from './files'

/** How files are told apart: by an icon in color for each kind, or by one line icon. */
export const fileIconStyles = ['material', 'simple'] as const

/** One of `fileIconStyles`. */
export type FileIconStyle = (typeof fileIconStyles)[number]

/** What decides the icon of an entry. */
export interface FileIconSubject {
  name: string
  kind: FileEntry['kind']
  /** Whether what a folder has shows below it. */
  isUnfolded: boolean
}
