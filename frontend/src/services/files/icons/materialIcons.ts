import {
  file,
  fileExtensions,
  fileNames,
  folder,
  folderNames,
  iconDefinitions,
  light,
} from 'material-icon-theme/dist/material-icons.json'
import type { FileIconSet } from './fileIconSet'
import { type IconRules, iconNameOf } from './iconNameOf'
import { serverFileExtensions, serverFileNames } from './serverNames'

const images = import.meta.glob<string>('/node_modules/material-icon-theme/icons/*.svg', {
  eager: true,
  query: '?url',
  import: 'default',
})

const imageByFile = new Map(
  Object.entries(images).map(([path, address]) => [path.slice(path.lastIndexOf('/') + 1), address]),
)

const definitions: Record<string, { iconPath: string }> = iconDefinitions

const rules: IconRules = {
  file,
  folder,
  fileNames: { ...serverFileNames, ...fileNames },
  fileExtensions: { ...serverFileExtensions, ...fileExtensions },
  folderNames,
}

const rulesOnLight: IconRules = {
  ...rules,
  fileNames: { ...rules.fileNames, ...light.fileNames },
  fileExtensions: { ...rules.fileExtensions, ...light.fileExtensions },
  folderNames: { ...rules.folderNames, ...light.folderNames },
}

function addressOfIcon(icon: string): string {
  const path = definitions[icon]?.iconPath ?? ''
  const address = imageByFile.get(path.slice(path.lastIndexOf('/') + 1))
  if (!address) throw new Error(`no image for icon ${icon}; expected one of material-icon-theme`)
  return address
}

/**
 * The icons of Material Icon Theme for VS Code (MIT, material-extensions), by its rules.
 * This module holds all of them, so load it with loadMaterialIcons alone.
 *
 * @example materialIcons.addressOf({ name: 'main.go', kind: 'file', isUnfolded: false }, false)
 */
export const materialIcons: FileIconSet = {
  addressOf: (subject, isOnLight) =>
    addressOfIcon(iconNameOf(subject, isOnLight ? rulesOnLight : rules)),
}
