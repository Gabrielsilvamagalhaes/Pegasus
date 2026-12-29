import { describe, expect, it } from 'vitest'
import { type MarkdownSpan, readSpans } from '../markdownText'

const text = (value: string): MarkdownSpan => ({ type: 'text', text: value })
const link = (address: string, words = address): MarkdownSpan => ({
  type: 'link',
  spans: [text(words)],
  address,
})

describe('readSpans', () => {
  const cases: Record<string, MarkdownSpan[]> = {
    'plain words, 2 * 3 * 4': [text('plain words, 2 * 3 * 4')],
    'is **full** now': [text('is '), { type: 'strong', spans: [text('full')] }, text(' now')],
    'an *open* _question_': [
      text('an '),
      { type: 'emphasis', spans: [text('open')] },
      text(' '),
      { type: 'emphasis', spans: [text('question')] },
    ],
    '**a `b` c**': [
      { type: 'strong', spans: [text('a '), { type: 'code', text: 'b' }, text(' c')] },
    ],
    '*a **b***': [
      { type: 'emphasis', spans: [text('a '), { type: 'strong', spans: [text('b')] }] },
    ],
    'run `rm **` or ``a ` b``': [
      text('run '),
      { type: 'code', text: 'rm **' },
      text(' or '),
      { type: 'code', text: 'a ` b' },
    ],
    'some_file_name and __init__.py': [
      text('some_file_name and '),
      { type: 'strong', spans: [text('init')] },
      text('.py'),
    ],
    'still **being writ': [text('still **being writ')],
    '\\*no\\* \\`code\\`': [text('*no* `code`')],
    '<b onclick="x">hi</b> <img src=x>': [text('<b onclick="x">hi</b> <img src=x>')],
    '[docs](https://example.org/a_(b)) here': [
      link('https://example.org/a_(b)', 'docs'),
      text(' here'),
    ],
    '![logo](https://example.org/a.png)': [link('https://example.org/a.png', 'logo')],
    '[run](javascript:alert(1)) [x](file:///etc/passwd)': [
      text('[run](javascript:alert(1)) [x](file:///etc/passwd)'),
    ],
    'See https://example.org/a?b=1. Or <http://x.test/>': [
      text('See '),
      link('https://example.org/a?b=1'),
      text('. Or '),
      link('http://x.test/'),
    ],
  }
  for (const [written, spans] of Object.entries(cases)) {
    it(`reads ${written}`, () => expect(readSpans(written)).toEqual(spans))
  }

  it('leaves marks that nest without end as they are', () => {
    const deep = `${'**a *b '.repeat(40)}x${'* **'.repeat(40)}`
    expect(() => readSpans(deep)).not.toThrow()
  })

  it('stays quick with marks that never end', () => {
    const started = performance.now()
    for (const mark of ['*', '**a ', '`', '[a](', '_a ', '\\', '![']) readSpans(mark.repeat(3000))
    expect(performance.now() - started).toBeLessThan(2000)
  })
})
