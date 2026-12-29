import type { FileIconSubject } from '../../../types/files/fileIcon'

/** The icon of each name, in lower case. */
export type IconNames = Record<string, string>

/** Which icon each name gets, as an icon theme of VS Code says it. */
export interface IconRules {
  file: string
  folder: string
  fileNames: IconNames
  /** Without the first dot, such as `ts` or `spec.ts`. */
  fileExtensions: IconNames
  folderNames: IconNames
}

/** The endings of a name after each of its dots, the longest first. */
function extensionsOf(name: string): string[] {
  const parts = name.split('.')
  return parts.slice(1).map((_, at) => parts.slice(at + 1).join('.'))
}

function ownValue(names: IconNames, name: string): string | undefined {
  // A file may be called "constructor", which every object has.
  return Object.hasOwn(names, name) ? names[name] : undefined
}

/**
 * The name of the icon for an entry: by its whole name, then by its longest known
 * extension, then the one that every other entry gets.
 *
 * @example iconNameOf({ name: 'main.go', kind: 'file', isUnfolded: false }, rules) // 'go'
 */
export function iconNameOf({ name, kind, isUnfolded }: FileIconSubject, rules: IconRules): string {
  const known = name.toLowerCase()
  if (kind === 'folder') {
    const folder = ownValue(rules.folderNames, known) ?? rules.folder
    // The one for a light ground says so at its end: folder-idea-open_light.
    return isUnfolded ? folder.replace(/(_light)?$/, '-open$1') : folder
  }
  const byName = ownValue(rules.fileNames, known)
  if (byName) return byName
  for (const extension of extensionsOf(known)) {
    const icon = ownValue(rules.fileExtensions, extension)
    if (icon) return icon
  }
  return rules.file
}
