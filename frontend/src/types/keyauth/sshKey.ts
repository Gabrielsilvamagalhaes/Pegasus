/** A key that ssh-agent holds: HeldKey in Go. All of it is public. */
export interface HeldKey {
  fingerprint: string
  /** As SSH names it. One of a security key starts with `sk-`. */
  algorithm: string
  /** The size of an RSA key, and 0 for the others. */
  bits: number
  /** The comment of the key, which may be empty. */
  name: string
}

/** A key of ssh-agent that a host uses. An empty fingerprint is any key it holds. */
export type HeldKeyChoice = Pick<HeldKey, 'fingerprint' | 'name'>

/** The kinds of key that Pegasus makes: KeyKind in Go. */
export type NewKeyKind = 'ed25519' | 'rsa'

/** The key to make. `passphrase` is what was typed: pass it on and never keep it. */
export interface KeyWish {
  /** Of the private key file, in ~/.ssh. */
  name: string
  kind: NewKeyKind
  comment: string
  passphrase: string
  /** Puts the passphrase in the keyring once a host is saved with the key. */
  keepPassphrase: boolean
}

/** A key that was just made: MadeKey in Go. It holds nothing secret. */
export interface MadeKey {
  path: string
  /** The public half, as authorized_keys has it. */
  line: string
  fingerprint: string
  algorithm: string
}
