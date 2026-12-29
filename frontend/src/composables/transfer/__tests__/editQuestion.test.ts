import { expect, test } from 'vitest'
import { readEditQuestion } from '../editQuestion'

const plain = (text: string) => [{ text, escaped: false }]

test('reads what the agent wants to edit', () => {
  expect(readEditQuestion(plain('/srv/a\n12\nexisting\n\nweb-1'))).toEqual({
    path: plain('/srv/a'),
    size: 12,
    creates: false,
    askedPath: [],
    hostName: 'web-1',
  })
  expect(readEditQuestion(plain('/srv/a\n0\nnew\n/srv/b\nweb-1'))).toMatchObject({
    creates: true,
    askedPath: plain('/srv/b'),
  })
})

test.each(['', '/a\n12\nexisting\n', '/a\nmany\nnew\n\nweb', '/a\n1\nother\n\nweb'])(
  'does not guess at %j',
  (text) => {
    expect(readEditQuestion(plain(text))).toBeNull()
  },
)
