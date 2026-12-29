/** One part of a path, with the path that leads to it. */
export interface PathPart {
  name: string
  path: string
}

/**
 * The path of an entry of a folder.
 *
 * @example childPath('/', 'etc') // '/etc'
 */
export function childPath(folder: string, name: string): string {
  return folder === '/' ? `/${name}` : `${folder}/${name}`
}

/**
 * The folder that a path is in. The root is in itself.
 *
 * @example folderOf('/etc/hosts') // '/etc'
 */
export function folderOf(path: string): string {
  return path.slice(0, path.lastIndexOf('/')) || '/'
}

/**
 * The last name of a path.
 *
 * @example nameOf('/etc/hosts') // 'hosts'
 */
export function nameOf(path: string): string {
  return path.slice(path.lastIndexOf('/') + 1) || '/'
}

/**
 * Every folder on the way to a path, from the root to the path itself.
 *
 * @example partsOf('/etc/nginx').map((part) => part.name) // ['/', 'etc', 'nginx']
 */
export function partsOf(path: string): PathPart[] {
  const parts: PathPart[] = [{ name: '/', path: '/' }]
  let reached = '/'
  for (const name of path.split('/').filter(Boolean)) {
    reached = childPath(reached, name)
    parts.push({ name, path: reached })
  }
  return parts
}

/**
 * Whether a path is a folder or inside it.
 *
 * @example isWithin('/etc/nginx/a', '/etc') // true
 */
export function isWithin(path: string, folder: string): boolean {
  return path === folder || path.startsWith(folder === '/' ? '/' : `${folder}/`)
}

/**
 * Where a path is after the entry `from`, on the way to it, got the path `to`.
 *
 * @example movedPath('/a/b/c', '/a/b', '/a/x') // '/a/x/c'
 */
export function movedPath(path: string, from: string, to: string): string {
  return isWithin(path, from) ? to + path.slice(from.length) : path
}
