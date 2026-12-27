/** How a host authenticates: AuthMethod in Go. */
export type AuthMethod = 'password' | 'key'

/** The method of a host and, for a key, where its file is. It holds no secret. */
export interface HostAuthentication {
  method: AuthMethod
  /** Empty unless the method is `key`. */
  keyPath: string
}
