function refuse(code: string, expected: string, value: string): never {
  const detail = `invalid key path: "${value}"; expected ${expected}`
  throw new Error(detail, { cause: { code, detail, params: { value } } })
}

/**
 * Refuses a key path the backend would refuse, with the same codes: the rule of
 * `Authentication.Validate` in internal/host. The form needs it before the host
 * is saved, or a new host would stay behind set to a password.
 *
 * @example assertKeyPath('~/.ssh/id_ed25519')
 */
export function assertKeyPath(typed: string): void {
  const path = typed.trim()
  if (!path) refuse('keyauth.path_required', 'the path of a private key file', path)
  if (path.startsWith('/') || path.startsWith('~/')) return
  refuse('keyauth.path_relative', 'an absolute path or one starting with ~/', path)
}
