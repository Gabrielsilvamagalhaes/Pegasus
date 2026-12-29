/** A stretch of text in a paragraph. */
export type MarkdownSpan =
  | { type: 'text' | 'code'; text: string }
  | { type: 'strong' | 'emphasis'; spans: MarkdownSpan[] }
  | { type: 'link'; spans: MarkdownSpan[]; address: string }

type SpanReader = (match: RegExpExecArray, depth: number) => MarkdownSpan

/** Deeper marks stay as they were written: nobody nests that much on purpose. */
const maxDepth = 6

/** Words keep their underscores: some_file_name is no emphasis. */
const isAfterWord = (text: string, at: number) => /\w/.test(text[at - 1] ?? '')

const plain = (text: string): MarkdownSpan => ({ type: 'text', text })
const linkTo = (address: string, text: string, depth: number): MarkdownSpan => ({
  type: 'link',
  spans: readSpans(text, depth + 1),
  address,
})

/** What can begin at a place in the text, the first that fits. All are sticky. */
const spanReaders: readonly { pattern: RegExp; read: SpanReader }[] = [
  { pattern: /\\([!-/:-@[-`{-~])/y, read: ([, escaped = '']) => plain(escaped) },
  {
    pattern: /(`+)(?!`)([^\n]*?[^`\n])\1(?!`)/y,
    read: ([, , code = '']) => ({ type: 'code', text: code.replace(/^ (.+) $/, '$1') }),
  },
  {
    // An image is a link to it: nothing is loaded because an agent wrote its address.
    pattern: /!?\[([^\]\n]*)\]\(<?(https?:\/\/(?:[^\s()<>]|\([^\s()<>]*\))+)>?(?: +"[^"\n]*")?\)/y,
    read: ([, text = '', address = ''], depth) => linkTo(address, text || address, depth),
  },
  {
    pattern: /<(https?:\/\/[^\s<>]+)>/y,
    read: ([, address = '']) => ({ type: 'link', spans: [plain(address)], address }),
  },
  {
    pattern: /https?:\/\/[^\s<>"'`*]*[^\s<>"'`*.,;:!?)\]}_]/y,
    read: ([address]) => ({ type: 'link', spans: [plain(address)], address }),
  },
  {
    pattern: /\*\*(?=[^\s*])([^\n]*?[^\s])\*\*(?!\*)|__(?=[^\s_])([^\n]*?[^\s])__(?!\w)/y,
    read: ([, stars, lines], depth) => ({
      type: 'strong',
      spans: readSpans(stars ?? lines ?? '', depth + 1),
    }),
  },
  {
    pattern:
      /\*(?=[^\s*])((?:\*\*[^*\n]+\*\*|[^*\n])*)(?<=\S)\*(?!\*)|_(?=[^\s_])([^_\n]+)(?<=\S)_(?!\w)/y,
    read: ([, star, line], depth) => ({
      type: 'emphasis',
      spans: readSpans(star ?? line ?? '', depth + 1),
    }),
  },
]

/** Only here can something other than text begin. */
const beginnings = /[\\`![<*_]|https?:\/\//g

function spanAt(
  text: string,
  at: number,
  depth: number,
): { span: MarkdownSpan; end: number } | null {
  if (text[at] === '_' && isAfterWord(text, at)) return null
  for (const { pattern, read } of spanReaders) {
    pattern.lastIndex = at
    const match = pattern.exec(text)
    if (match) return { span: read(match, depth), end: at + match[0].length }
  }
  return null
}

function addText(spans: MarkdownSpan[], text: string): void {
  const last = spans.at(-1)
  if (last?.type === 'text') last.text += text
  else if (text) spans.push(plain(text))
}

/**
 * Reads the marks inside a paragraph: bold, emphasis, code and web links. Everything
 * else, HTML above all, is the text it looks like.
 *
 * @example readSpans('The disk is **full**') // [{ type: 'text', … }, { type: 'strong', … }]
 */
export function readSpans(text: string, depth = 0): MarkdownSpan[] {
  if (depth > maxDepth) return [plain(text)]
  const spans: MarkdownSpan[] = []
  let done = 0
  for (const { index } of text.matchAll(beginnings)) {
    const found = index >= done ? spanAt(text, index, depth) : null
    if (!found) continue
    addText(spans, text.slice(done, index))
    if (found.span.type === 'text') addText(spans, found.span.text)
    else spans.push(found.span)
    done = found.end
  }
  addText(spans, text.slice(done))
  return spans
}
