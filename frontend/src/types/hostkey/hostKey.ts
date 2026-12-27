/** Identifies one question about a host key. The backend creates it. */
export type HostKeyQuestionId = string

/** Where a server listens. A host key belongs to it, not to a user or a saved host. */
export interface HostKeyEndpoint {
  address: string
  port: number
}

/** A public key as people compare it. It is not a secret. */
export interface HostKeyIdentity {
  /** The SSH key type, for example `ssh-ed25519`. */
  algorithm: string
  /** `SHA256:` plus base64, as ssh-keygen prints it. */
  fingerprint: string
}

/** A connection waits for the user to say whether this server's key is trusted. */
export interface HostKeyQuestion extends HostKeyEndpoint, HostKeyIdentity {
  id: HostKeyQuestionId
}
