import { expect, test } from 'vitest'
import { formedWords } from '../formedWords'

const waits = (text: string, before = '') =>
  formedWords(formedWords([], before), text).map(({ letters }) => letters.map(({ wait }) => wait))

test('brings the letters one after the other', () => {
  expect(waits('git pull')).toEqual([
    [0, 26, 52],
    [78, 104, 130, 156],
  ])
})

test('leaves the words that are there alone, also when only their look changes', () => {
  const first = formedWords([], 'mostra o')
  const next = formedWords(first, 'Mostra o log.')
  expect(next.map(({ key }) => key).slice(0, 2)).toEqual(first.map(({ key }) => key))
  expect(next[0]?.letters.map(({ wait }) => wait)).toEqual(first[0]?.letters.map((l) => l.wait))
  expect(next[2]?.letters.map(({ wait }) => wait)).toEqual([0, 26, 52, 78])
})

test('forms a word again when it was another one', () => {
  expect(waits('git pull', 'git pool')).toEqual([
    [0, 26, 52],
    [0, 26, 52, 78],
  ])
})

test('has every letter there before the next text comes', () => {
  expect(Math.max(...waits('a'.repeat(200)).flat())).toBeLessThan(900)
  expect(waits('  ')).toEqual([])
})
