/** What Docker calls a volume that nobody named. */
const madeUpName = /^[0-9a-f]{64}$/

/**
 * Whether somebody named the volume. Docker gives the others a random name of 64 digits.
 *
 * @example isNamedVolume('shop_mysql') // true
 */
export function isNamedVolume(name: string): boolean {
  return !madeUpName.test(name)
}

/**
 * The name of a volume in a narrow place: of a random one only the start.
 *
 * @example shortVolumeName(name) // 'c3f81a90be27'
 */
export function shortVolumeName(name: string): string {
  return isNamedVolume(name) ? name : name.slice(0, 12)
}
