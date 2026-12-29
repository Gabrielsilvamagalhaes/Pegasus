import { describe, expect, it } from 'vitest'
import { type MarkdownBlock, readMarkdown } from '../markdownBlocks'

const paragraph = (text: string): MarkdownBlock => ({
  type: 'paragraph',
  spans: [{ type: 'text', text }],
})

describe('readMarkdown', () => {
  it('reads paragraphs, keeping the line ends in them', () => {
    expect(readMarkdown('one\ntwo\r\n\nthree\n')).toEqual([
      paragraph('one\ntwo'),
      paragraph('three'),
    ])
  })

  it('reads headings, rules and quotes', () => {
    expect(readMarkdown('## Disk ##\ntext\n***\n> said\n> twice')).toEqual([
      { type: 'heading', spans: [{ type: 'text', text: 'Disk' }] },
      paragraph('text'),
      { type: 'rule' },
      { type: 'quote', blocks: [paragraph('said\ntwice')] },
    ])
  })

  it('reads code as it is, also before its end is written', () => {
    expect(readMarkdown('Run:\n```sh\n# **no** mark\n\n  ls\n```\ndone')).toEqual([
      paragraph('Run:'),
      { type: 'code', text: '# **no** mark\n\n  ls' },
      paragraph('done'),
    ])
    expect(readMarkdown('```\nls -l')).toEqual([{ type: 'code', text: 'ls -l' }])
    expect(readMarkdown('````\n```\n````')).toEqual([{ type: 'code', text: '```' }])
  })

  it('reads lists with items of several blocks and lists in them', () => {
    expect(
      readMarkdown('Two:\n1. first\n   goes on\n\n   ```\n   ls\n   ```\n2. second\n   - in it'),
    ).toEqual([
      paragraph('Two:'),
      {
        type: 'list',
        start: 1,
        items: [
          [paragraph('first\ngoes on'), { type: 'code', text: 'ls' }],
          [paragraph('second'), { type: 'list', start: null, items: [[paragraph('in it')]] }],
        ],
      },
    ])
  })

  it('keeps items apart by an empty line in one list, and ends it at a paragraph', () => {
    expect(readMarkdown('- a\n\n- b\n\nafter')).toEqual([
      { type: 'list', start: null, items: [[paragraph('a')], [paragraph('b')]] },
      paragraph('after'),
    ])
    expect(readMarkdown('- a\n1. b')).toHaveLength(2)
  })

  it('drops marks that change the order of the letters', () => {
    expect(readMarkdown('rm \u202egpj.x')).toEqual([paragraph('rm gpj.x')])
  })

  it('keeps the columns of a table', () => {
    expect(readMarkdown('| a | b |\n|---|---|\n| 1 | 2 |')).toEqual([
      { type: 'code', text: '| a | b |\n|---|---|\n| 1 | 2 |' },
    ])
  })

  it('takes a negative number or a dash in a text for no list', () => {
    expect(readMarkdown('-5 degrees\n--help shows it')).toEqual([
      paragraph('-5 degrees\n--help shows it'),
    ])
  })

  it('does not follow lists and quotes without end', () => {
    expect(() => readMarkdown('> '.repeat(5000))).not.toThrow()
    expect(() => readMarkdown('- '.repeat(5000).concat('x'))).not.toThrow()
  })
})
