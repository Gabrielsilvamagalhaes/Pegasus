const inputTags = /<input\b(?:"[^"]*"|'[^']*'|[^>"'])*>/g
/** A static password type, or one a binding decides: it can become a password. */
const secretInput = /\stype\s*=\s*["']?password|(?:\s:|\sv-bind:|\s\.)type\b|\sv-bind=/
/** Inputs made in code: `h('input', { type: 'password' })`, `field.type = 'password'`. */
const secretInCode = /\btype['"]?\s*[:=,]\s*(?:[^\n;,<>]*\?[^\n;,<>]*)?['"`]password['"`]/

/**
 * Whether a source file can put a password field on screen.
 *
 * @example if (hasPasswordField(source)) expect(source).toContain('useFormSecret(')
 */
export function hasPasswordField(source: string): boolean {
  const tags = source.match(inputTags) ?? []
  return tags.some((tag) => secretInput.test(tag)) || secretInCode.test(source)
}
