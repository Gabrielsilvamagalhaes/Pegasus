/** How a host authenticates: AuthMethod in Go. */
export type AuthMethod = 'password' | 'key' | 'ssh-agent'

/** What a private key file says without its passphrase: KeyFacts in Go. */
export interface KeyFacts {
  /** As SSH names it, such as `ssh-ed25519`. Empty when an encrypted file does not say it. */
  algorithm: string
  hasPassphrase: boolean
}

/** The method of a host and which key it uses. It holds no secret. */
export interface HostAuthentication {
  method: AuthMethod
  /** Empty unless the method is `key`. */
  keyPath: string
  /** The fingerprint of the key in ssh-agent, empty for any it holds. */
  agentKey: string
  /** The name of that key when it was chosen, to show it when ssh-agent has it no more. */
  agentKeyName: string
}

/** The login of a new host. */
export const passwordAuthentication: HostAuthentication = {
  method: 'password',
  keyPath: '',
  agentKey: '',
  agentKeyName: '',
}
