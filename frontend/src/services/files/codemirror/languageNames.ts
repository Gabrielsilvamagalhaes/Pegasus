/** The languages that get colours. */
export type LanguageName =
  | 'css'
  | 'dockerfile'
  | 'go'
  | 'html'
  | 'javascript'
  | 'json'
  | 'markdown'
  | 'nginx'
  | 'php'
  | 'properties'
  | 'python'
  | 'shell'
  | 'sql'
  | 'toml'
  | 'typescript'
  | 'yaml'

/** The first that fits wins, so what is special comes before what is general. */
const byPath: readonly (readonly [RegExp, LanguageName])[] = [
  [/(^|\/)nginx[^/]*\.conf$|\/nginx\/(.*\.conf|sites-[^/]+\/[^/]+)$|\.nginx$/i, 'nginx'],
  [/(^|\/)(docker|container)file(\.[^/]+)?$|\.dockerfile$/i, 'dockerfile'],
  [/\.(sh|bash|zsh|ksh)$|\/\.?(bash|zsh)(rc|env|_[a-z]+)$|\/\.?profile$/i, 'shell'],
  [/\.ya?ml$/i, 'yaml'],
  [/\.(json|jsonc|webmanifest)$/i, 'json'],
  [/\.toml$/i, 'toml'],
  [/\.py$/i, 'python'],
  [/\.[cm]?jsx?$/i, 'javascript'],
  [/\.[cm]?tsx?$/i, 'typescript'],
  [/\.(html?|xml|svg|vue)$/i, 'html'],
  [/\.(css|scss|less)$/i, 'css'],
  [/\.(php|phtml)$/i, 'php'],
  [/\.go$/i, 'go'],
  [/\.sql$/i, 'sql'],
  [/\.(md|markdown)$/i, 'markdown'],
  [/\.(ini|cfg|cnf|conf|properties|env|desktop)$|\/\.env(\.[^/]+)?$/i, 'properties'],
  [/\.(service|socket|timer|mount|target|path|slice|network|netdev)$/i, 'properties'],
  [/\/\.(gitconfig|editorconfig|npmrc|my\.cnf)$/i, 'properties'],
]

/** For scripts, whose name often says nothing. */
const byFirstLine: readonly (readonly [RegExp, LanguageName])[] = [
  [/^#!.*\b(ba|da|z|k)?sh\b/, 'shell'],
  [/^#!.*\bpython/, 'python'],
  [/^#!.*\b(node|deno|bun)\b/, 'javascript'],
  [/^#!.*\bphp/, 'php'],
]

/**
 * The language of a file by its path, or else by its first line. Null for plain text.
 *
 * @example languageOf('/etc/nginx/nginx.conf', '') // 'nginx'
 */
export function languageOf(path: string, firstLine: string): LanguageName | null {
  const named = byPath.find(([pattern]) => pattern.test(path))
  const found = named ?? byFirstLine.find(([pattern]) => pattern.test(firstLine))
  return found?.[1] ?? null
}
