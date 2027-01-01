/** What a stretch of SQL is, for its color. */
export type SqlPieceKind = 'keyword' | 'string' | 'number' | 'comment' | 'plain'

/** A stretch of SQL. All of them together are the text. */
export interface SqlPiece {
  kind: SqlPieceKind
  text: string
}

/** The words of statements that read. */
const keywords = new Set(
  (
    'all analyze and any as asc between by case cast char collate columns convert cross current databases ' +
    'desc describe dense_rank distinct div else end escape except exists explain false following for ' +
    'force from full group grouping having if ignore in index indexes inner intersect interval into is join ' +
    'json_table key keys left like limit mod natural not null offset on or order outer over partition ' +
    'preceding range recursive regexp right rlike row rows schemas select separator show sounds ' +
    'straight_join table tables then true unbounded union unique use using values variables when where ' +
    'window with xor create'
  ).split(' '),
)

/** In the order they are tried: a comment, a text, a name in backticks, a number, a word. */
const pattern = new RegExp(
  [
    String.raw`(?<comment>/\*[\s\S]*?(?:\*/|$)|#[^\n]*|--(?=\s|$)[^\n]*)`,
    String.raw`(?<string>'(?:[^'\\]|\\[\s\S]|'')*(?:'|$)|"(?:[^"\\]|\\[\s\S]|"")*(?:"|$))`,
    '(?<name>`[^`]*(?:`|$))',
    String.raw`(?<number>\b\d+(?:\.\d+)?\b)`,
    String.raw`(?<word>[\p{L}_$][\p{L}\d_$]*)`,
  ].join('|'),
  'gu',
)

function kindOf(groups: Record<string, string | undefined>): SqlPieceKind {
  if (groups.comment !== undefined) return 'comment'
  if (groups.string !== undefined) return 'string'
  if (groups.number !== undefined) return 'number'
  return keywords.has(groups.word?.toLowerCase() ?? '') ? 'keyword' : 'plain'
}

/**
 * Cuts SQL of MySQL into stretches by their color. It only colors: internal/mysql decides
 * what a statement does.
 *
 * @example sqlPieces("SELECT 'a'") // keyword, plain, string
 */
export function sqlPieces(text: string): SqlPiece[] {
  const pieces: SqlPiece[] = []
  const add = (kind: SqlPieceKind, piece: string) => {
    const last = pieces.at(-1)
    if (kind === 'plain' && last?.kind === 'plain') last.text += piece
    else if (piece) pieces.push({ kind, text: piece })
  }
  let end = 0
  for (const match of text.matchAll(pattern)) {
    add('plain', text.slice(end, match.index))
    add(kindOf(match.groups ?? {}), match[0])
    end = match.index + match[0].length
  }
  add('plain', text.slice(end))
  return pieces
}
