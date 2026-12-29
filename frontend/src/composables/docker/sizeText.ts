/**
 * Puts a space before the unit of a size that Docker wrote.
 *
 * @example sizeText('212MB') // '212 MB'
 */
export function sizeText(size: string): string {
  return size.replace(/^([\d.]+)([A-Za-z]+)$/, '$1 $2')
}
