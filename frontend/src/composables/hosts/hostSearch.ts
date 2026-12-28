import type { Host, HostDetails } from '../../types/hosts/host'

/** Where and as whom a connection goes. */
export type ConnectionTarget = Pick<HostDetails, 'user' | 'address' | 'port'>

const defaultPort = 22
const highestPort = 65535

/** The brackets of an IPv6 address keep its colons from being read as a port. */
const typedTarget =
  /^(?<user>[^@\s]+)@(?:\[(?<ipv6>[^\]\s]+)\]|(?<name>[^@\s:[\]]+))(?::(?<port>\d{1,5}))?$/

/**
 * Writes a target the way `parseTarget` reads it.
 *
 * @example targetText({ user: 'deploy', address: '10.0.0.7', port: 22 }) // 'deploy@10.0.0.7:22'
 */
export function targetText({ user, address, port }: ConnectionTarget): string {
  return `${user}@${address.includes(':') ? `[${address}]` : address}:${port}`
}

/**
 * Reads `user@address` or `user@address:port`, or null when the text is neither.
 *
 * @example parseTarget('deploy@[2001:db8::7]:2222')?.port // 2222
 */
export function parseTarget(typed: string): ConnectionTarget | null {
  const { user, ipv6, name, port } = typedTarget.exec(typed.trim())?.groups ?? {}
  const address = ipv6 ?? name
  if (!user || !address) return null
  const number = port ? Number(port) : defaultPort
  return number >= 1 && number <= highestPort ? { user, address, port: number } : null
}

/**
 * Whether every word typed is in the name, a tag or the target of the host.
 *
 * @example isFound(host, 'web prod') // true for web-1 with the tag Prod
 */
export function isFound(host: Host, typed: string): boolean {
  const text = [host.name, targetText(host), ...host.tags].join(' ').toLowerCase()
  return typed
    .toLowerCase()
    .split(/\s+/)
    .every((word) => text.includes(word))
}
