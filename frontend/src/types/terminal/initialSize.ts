import type { TerminalSize } from './terminal'

/**
 * Where every PTY starts. The terminal sends its real size as soon as it is drawn.
 *
 * @example service.openHost(host.id, initialTerminalSize)
 */
export const initialTerminalSize: Readonly<TerminalSize> = { columns: 80, rows: 24 }
