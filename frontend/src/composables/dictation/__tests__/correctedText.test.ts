import { expect, test } from 'vitest'
import { correctedText } from '../correctedText'

test('has all of the text, with the words that are not as they were', () => {
  const parts = correctedText('git pool on prod', '\ngit  pull on prod-01.')
  expect(parts.map(({ text }) => text).join('')).toBe('\ngit  pull on prod-01.')
  expect(parts.filter(({ isChanged }) => isChanged).map(({ text }) => text)).toEqual([
    'pull',
    'prod-01.',
  ])
})

test('changes nothing where only the look of a word is another', () => {
  expect(correctedText('git pull', 'Git pull.').some(({ isChanged }) => isChanged)).toBe(false)
  expect(correctedText('', '')).toEqual([])
})
