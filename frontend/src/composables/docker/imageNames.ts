import type { ImageName } from '../../types/docker/docker'

/**
 * What Docker wrote for a repository or a tag, empty when there is none.
 *
 * @example knownName('<none>') // ''
 */
export function knownName(text: string): string {
  return text === '<none>' ? '' : text
}

/**
 * Tells one row of the images from the others: an image has a row for each of its tags.
 *
 * @example imageKey(image) // 'sha256:ab… redis:7'
 */
export function imageKey({ id, repository, tag }: ImageName): string {
  return `${id} ${repository}:${tag}`
}

/**
 * Whether Docker can find the image by a name, and not only by its ID.
 *
 * @example hasFullName({ id, repository: 'redis', tag: '<none>' }) // false
 */
export function hasFullName({ repository, tag }: ImageName): boolean {
  return !!knownName(repository) && !!knownName(tag)
}

/**
 * How to call an image in a sentence: its full name, or the short form of its ID.
 *
 * @example imageTitle(image) // 'redis:7'
 */
export function imageTitle(image: ImageName): string {
  if (hasFullName(image)) return `${image.repository}:${image.tag}`
  return image.id.replace(/^sha256:/, '').slice(0, 12)
}
