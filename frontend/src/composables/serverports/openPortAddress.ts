import type { OpenPort } from '../../types/serverports/serverPort'

/**
 * Where a port is on this computer, as it is shown and copied. HTTPS is said, because a
 * browser tries HTTP first.
 *
 * @example openPortAddress(port) // 'localhost:3000' or 'https://localhost:8443'
 */
export function openPortAddress({ scheme, localPort }: OpenPort): string {
  return `${scheme === 'https' ? 'https://' : ''}localhost:${localPort}`
}

/**
 * What the browser opens, or null for a port that is not a web page.
 *
 * @example const page = openPortPage(port); if (page) links.open(page)
 */
export function openPortPage({ scheme, localPort }: OpenPort): string | null {
  return scheme ? `${scheme}://localhost:${localPort}` : null
}

/** What the user should know about an open port, under `serverports.note`. */
export type OpenPortNote = 'taken' | 'notWeb' | 'certificate'

/** Below it a port always gets another number, which says nothing about this computer. */
const firstFreeForAll = 1024

/**
 * Returns what to say under an open port, in the order to say it.
 *
 * @example openPortNotes(port).map((note) => t(`serverports.note.${note}`, { ...port }))
 */
export function openPortNotes({ port, localPort, scheme }: OpenPort): OpenPortNote[] {
  const notes: OpenPortNote[] = []
  if (port >= firstFreeForAll && port !== localPort) notes.push('taken')
  if (scheme === '') notes.push('notWeb')
  if (scheme === 'https') notes.push('certificate')
  return notes
}
