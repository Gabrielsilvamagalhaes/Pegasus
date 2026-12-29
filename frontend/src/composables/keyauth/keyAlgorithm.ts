/** The kinds of key that have a name in `keyauth.file.algorithm`. */
export type KeyAlgorithmName = 'ed25519' | 'rsa' | 'ecdsa' | 'dsa' | 'other'

/**
 * Names the kind of a key as people know it. `ssh` is how the protocol names it, with
 * the curve or, for a security key, a prefix.
 *
 * @example keyAlgorithmName('ecdsa-sha2-nistp256') // 'ecdsa'
 */
export function keyAlgorithmName(ssh: string): KeyAlgorithmName {
  if (ssh.includes('ed25519')) return 'ed25519'
  if (ssh.includes('ecdsa')) return 'ecdsa'
  if (ssh.includes('rsa')) return 'rsa'
  return ssh.includes('dss') ? 'dsa' : 'other'
}
