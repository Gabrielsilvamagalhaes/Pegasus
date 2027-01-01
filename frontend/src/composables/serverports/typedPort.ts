import type { ServerPort } from '../../types/serverports/serverPort'

/**
 * Reads the number of a port that the user typed. One that the server told about keeps
 * its address and name. Returns null for anything but 1 to 65535.
 *
 * @example typedPort('4000', listening) // { port: 4000, address: '127.0.0.1', name: '' }
 */
export function typedPort(text: string, listening: readonly ServerPort[]): ServerPort | null {
  const port = /^\d{1,5}$/.test(text.trim()) ? Number(text) : 0
  if (port < 1 || port > 65535) return null
  return listening.find((one) => one.port === port) ?? { port, address: '127.0.0.1', name: '' }
}
