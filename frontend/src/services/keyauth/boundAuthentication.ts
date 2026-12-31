import type { AuthMethod, HostAuthentication } from '../../types/keyauth/authentication'

/**
 * An Authentication as Wails sends and takes it. The method is a plain string: the
 * generated functions take a TS enum, which a string literal type would not match.
 */
export type BoundAuthentication = Omit<HostAuthentication, 'method'> & { method: string }

const methods: readonly AuthMethod[] = ['password', 'key', 'ssh-agent']

/**
 * Reads an authentication of the backend. A method this window does not know is a
 * password, which at least asks.
 *
 * @example readAuthentication(await bindings.HostAuthentication(id))
 */
export function readAuthentication(bound: BoundAuthentication): HostAuthentication {
  const { keyPath, agentKey, agentKeyName } = bound
  const method = methods.find((known) => known === bound.method) ?? 'password'
  return { method, keyPath, agentKey, agentKeyName }
}
