/** How a host authenticates: AuthMethod in Go. */
export type AuthMethod = 'password' | 'key'

/** What a private key file says without its passphrase: KeyFacts in Go. */
export interface KeyFacts {
  /** As SSH names it, such as `ssh-ed25519`. Empty when an encrypted file does not say it. */
  algorithm: string
  hasPassphrase: boolean
}

/** The method of a host and, for a key, where its file is. It holds no secret. */
export interface HostAuthentication {
  method: AuthMethod
  /** Empty unless the method is `key`. */
  keyPath: string
}
