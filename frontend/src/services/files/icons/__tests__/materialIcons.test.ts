import {
  fileExtensions,
  fileNames,
  folderNames,
  light,
} from 'material-icon-theme/dist/material-icons.json'
import { expect, test } from 'vitest'
import type { FileIconSubject } from '../../../../types/files/fileIcon'
import { loadMaterialIcons } from '../loadMaterialIcons'
import { serverFileExtensions, serverFileNames } from '../serverNames'

const images = import.meta.glob<string>(
  '/node_modules/material-icon-theme/icons/{go,nginx,docker,settings,key,console,tune,file,folder-src-open}.svg',
  {
    eager: true,
    query: '?url',
    import: 'default',
  },
)
const imageOf = (file: string) => images[`/node_modules/material-icon-theme/icons/${file}`]
const icons = await loadMaterialIcons()

function addressOf(name: string, kind: FileIconSubject['kind'] = 'file', isOnLight = false) {
  return icons.addressOf({ name, kind, isUnfolded: false }, isOnLight)
}

test.each([
  ['main.go', 'go.svg'],
  ['nginx.conf', 'nginx.svg'],
  ['Dockerfile', 'docker.svg'],
  ['docker-compose.yml', 'docker.svg'],
  ['storefront.service', 'settings.svg'],
  ['authorized_keys', 'key.svg'],
  ['.bashrc', 'console.svg'],
  ['.env', 'tune.svg'],
  ['whatever', 'file.svg'],
])('%s has %s', (name, file) => expect(addressOf(name)).toBe(imageOf(file)))

test('an open folder and a light window have images of their own', () => {
  const src = { name: 'src', kind: 'folder', isUnfolded: true } as const
  expect(icons.addressOf(src, false)).toBe(imageOf('folder-src-open.svg'))
  const [name] = Object.entries(light.fileExtensions)[0] ?? ['']
  expect(addressOf(`a.${name}`, 'file', true)).not.toBe(addressOf(`a.${name}`))
})

// An icon that a new version of the package names in another way would throw in the tree.
test('every name that is known has an image', () => {
  const files = [fileNames, light.fileNames, serverFileNames].flatMap(Object.keys)
  const extensions = [fileExtensions, light.fileExtensions, serverFileExtensions]
  const names = [...files, ...extensions.flatMap(Object.keys).map((ending) => `a.${ending}`)]
  for (const isOnLight of [false, true]) {
    for (const name of names) expect(addressOf(name, 'file', isOnLight)).toBeTruthy()
    for (const name of Object.keys(folderNames)) {
      const folder = { name, kind: 'folder', isUnfolded: true } as const
      expect(icons.addressOf(folder, isOnLight)).toBeTruthy()
    }
  }
})
