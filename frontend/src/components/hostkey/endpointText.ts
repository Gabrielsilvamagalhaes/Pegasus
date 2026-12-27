import type { HostKeyEndpoint } from '../../types/hostkey/hostKey'

/**
 * Writes an endpoint as the backend does, with IPv6 addresses in brackets so
 * the port cannot be read as part of the address.
 *
 * @example endpointText({ address: '::1', port: 22 }) // '[::1]:22'
 */
export function endpointText({ address, port }: HostKeyEndpoint): string {
  return address.includes(':') ? `[${address}]:${port}` : `${address}:${port}`
}
