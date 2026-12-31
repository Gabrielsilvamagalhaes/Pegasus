import type { NewKeyKind } from '../../types/keyauth/sshKey'

/**
 * Suggests the file of a new key: as ssh-keygen names it, with the host after it.
 *
 * @example newKeyName('ed25519', 'web prod') // 'id_ed25519_web-prod'
 */
export function newKeyName(kind: NewKeyKind, host: string): string {
  const slug = host.replace(/[^A-Za-z0-9._-]+/g, '-').replace(/^[-.]+|[-.]+$/g, '')
  const name = slug ? `id_${kind}_${slug}` : `id_${kind}`
  return name.endsWith('.pub') ? `${name}-key` : name
}
