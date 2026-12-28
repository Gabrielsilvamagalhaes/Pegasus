/**
 * The end of a path, which tells folders apart in a narrow place: at most its last
 * two names.
 *
 * @example shortDirectory('/srv/app/current/public') // '…/current/public'
 */
export function shortDirectory(path: string): string {
  const names = path.split('/').filter((name) => name !== '')
  return names.length > 2 ? `…/${names.slice(-2).join('/')}` : path
}
