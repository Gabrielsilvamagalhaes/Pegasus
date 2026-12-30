import { expect, test } from 'vitest'
import { keptWords } from '../keptWords'

test.each([
  ['', '', []],
  ['', 'git pull', [-1, -1]],
  ['git pull', 'git pull', [0, 1]],
  ['mostra o', 'Mostra o log.', [0, 1, -1]],
  ['git pool now', 'git pull now', [0, -1, 2]],
  ['open the port', 'please open up the port', [-1, 0, -1, 1, 2]],
  ['well open the port', 'open the port', [1, 2, 3]],
  ['a b a', 'a a', [0, 2]],
  ['- one', '– one', [-1, 1]],
])('finds the words of %j that are still in %j', (previous, next, kept) => {
  const wordsOf = (text: string) => text.split(' ').filter(Boolean)
  expect(keptWords(wordsOf(previous), wordsOf(next))).toEqual(kept)
})
