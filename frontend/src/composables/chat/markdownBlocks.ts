import { type MarkdownSpan, readSpans } from './markdownText'

/** A part of a text that stands on its own. */
export type MarkdownBlock =
  | { type: 'paragraph' | 'heading'; spans: MarkdownSpan[] }
  | { type: 'code'; text: string }
  | { type: 'list'; start: number | null; items: MarkdownBlock[][] }
  | { type: 'quote'; blocks: MarkdownBlock[] }
  | { type: 'rule' }

/** A block and the line after it. */
interface ReadBlock {
  block: MarkdownBlock
  end: number
}
type BlockReader = (lines: readonly string[], at: number, depth: number) => ReadBlock | null

/** Deeper lists and quotes are shown as the text they are. */
const maxDepth = 6

const fence = /^ {0,3}(`{3,}|~{3,})[^`]*$/
const heading = /^ {0,3}#{1,6}\s+(.*?)\s*#*\s*$/
const rule = /^ {0,3}([-*_])(?:\s*\1){2,}\s*$/
const quote = /^ {0,3}>\s?/
const bullet = /^( {0,3})(?:([-*+])|(\d{1,9})[.)])( +)(?=\S)/
const tableRow = /^\s*\|.*\|\s*$/
const isBlank = (line: string) => line.trim() === ''

/** The first line from `at` on that `isInside` refuses. */
function endOf(lines: readonly string[], at: number, isInside: (line: string) => boolean): number {
  const length = lines.slice(at).findIndex((line) => !isInside(line))
  return length < 0 ? lines.length : at + length
}

/** Without its end the block goes on to the last line: the rest is still being written. */
const readFence: BlockReader = (lines, at) => {
  const mark = fence.exec(lines[at] ?? '')?.[1]
  if (!mark) return null
  const isInside = (line: string) => !(line.trim().startsWith(mark) && /^[`~]+$/.test(line.trim()))
  const end = endOf(lines, at + 1, isInside)
  return { block: { type: 'code', text: lines.slice(at + 1, end).join('\n') }, end: end + 1 }
}

const readHeading: BlockReader = (lines, at) => {
  const text = heading.exec(lines[at] ?? '')?.[1]
  return text ? { block: { type: 'heading', spans: readSpans(text) }, end: at + 1 } : null
}

const readRule: BlockReader = (lines, at) =>
  rule.test(lines[at] ?? '') ? { block: { type: 'rule' }, end: at + 1 } : null

/** Letters of one width keep the columns together: there are no tables in the chat. */
const readTable: BlockReader = (lines, at) => {
  const end = endOf(lines, at, (line) => tableRow.test(line))
  if (end - at < 2) return null
  return { block: { type: 'code', text: lines.slice(at, end).join('\n') }, end }
}

const readQuote: BlockReader = (lines, at, depth) => {
  const end = endOf(lines, at, (line) => quote.test(line))
  if (end === at) return null
  const inner = lines.slice(at, end).map((line) => line.replace(quote, ''))
  return { block: { type: 'quote', blocks: readBlocks(inner, depth + 1) }, end }
}

/** An item goes on while its lines are indented or follow without an empty line. */
function endOfItem(lines: readonly string[], at: number): number {
  const isPart = (line: string, index: number): boolean => {
    const next = lines[at + 1 + index + 1] ?? ''
    if (isBlank(line)) return /^ {2,}\S/.test(next)
    if (/^ {2,}\S/.test(line)) return true
    return !bullet.test(line) && !isBlank(lines[at + index] ?? '') && !startsBlock(line)
  }
  const length = lines.slice(at + 1).findIndex((line, index) => !isPart(line, index))
  return length < 0 ? lines.length : at + 1 + length
}

function startsBlock(line: string): boolean {
  return [fence, heading, rule, quote].some((pattern) => pattern.test(line))
}

function readItem(
  lines: readonly string[],
  at: number,
  end: number,
  depth: number,
): MarkdownBlock[] {
  const [mark = ''] = bullet.exec(lines[at] ?? '') ?? []
  const indent = new RegExp(`^ {1,${Math.max(mark.length, 1)}}`)
  const rest = lines.slice(at + 1, end).map((line) => line.replace(indent, ''))
  return readBlocks([(lines[at] ?? '').slice(mark.length), ...rest], depth + 1)
}

const readList: BlockReader = (lines, at, depth) => {
  const first = bullet.exec(lines[at] ?? '')
  if (!first) return null
  const isNumbered = first[3] !== undefined
  const isNext = (line = '') => {
    const found = bullet.exec(line)
    return found !== null && (found[3] !== undefined) === isNumbered && !rule.test(line)
  }
  const items: MarkdownBlock[][] = []
  let next = at
  while (isNext(lines[next])) {
    const end = endOfItem(lines, next)
    items.push(readItem(lines, next, end, depth))
    // An empty line between two items leaves them in one list.
    next = isBlank(lines[end] ?? 'x') && isNext(lines[end + 1]) ? end + 1 : end
  }
  return { block: { type: 'list', start: isNumbered ? Number(first[3]) : null, items }, end: next }
}

const blockReaders = [readFence, readHeading, readRule, readTable, readQuote, readList]

function blockAt(lines: readonly string[], at: number, depth: number): ReadBlock | null {
  for (const read of depth > maxDepth ? [] : blockReaders) {
    const found = read(lines, at, depth)
    if (found) return found
  }
  return null
}

function readBlocks(lines: readonly string[], depth: number): MarkdownBlock[] {
  const blocks: MarkdownBlock[] = []
  let words: string[] = []
  const endParagraph = () => {
    if (words.length) blocks.push({ type: 'paragraph', spans: readSpans(words.join('\n')) })
    words = []
  }
  for (let at = 0; at < lines.length; ) {
    const found = blockAt(lines, at, depth)
    if (found || isBlank(lines[at] ?? '')) endParagraph()
    else words.push((lines[at] ?? '').trim())
    if (found) blocks.push(found.block)
    at = found?.end ?? at + 1
  }
  endParagraph()
  return blocks
}

/** They would show a command in another order than it is copied in. */
const directionOverrides = /[\u202a-\u202e\u2066-\u2069]/g

/**
 * Reads the Markdown an agent writes, also while it is being written. Nothing in it can
 * become more than text, lists, code and links: there is no HTML and no image.
 *
 * @example readMarkdown('Two files:\n- `a.log`\n- `b.log`')
 */
export function readMarkdown(text: string): MarkdownBlock[] {
  const plain = text.replace(directionOverrides, '').replace(/\r\n?/g, '\n')
  return readBlocks(plain.replace(/\t/g, '    ').split('\n'), 0)
}
