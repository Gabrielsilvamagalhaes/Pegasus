import { expect, test } from 'vitest'
import { readyModel, speechModel } from '../../../services/dictation/__tests__/FakeDictationService'
import { phraseSeconds, receivedPercent, wholeMegabytes } from '../speechModelSize'
import { spokenLanguage } from '../spokenLanguage'
import { wordsToCheck } from '../wordsToCheck'

test.each([
  ['Is port 5422 open on web-prod-1?', ['5422', 'web-prod-1']],
  ['Open 10.0.0.5:8080, then 8080.', ['10.0.0.5:8080', '8080']],
  ['Read /var/log/app2.log and 8080 and 8080', ['/var/log/app2.log', '8080']],
  ['reinicia a máquina-3', ['máquina-3']],
  ['git pull', []],
  ['', []],
])('finds the words with a digit in %j', (text, words) => {
  expect(wordsToCheck(text)).toEqual(words)
})

test('writes sizes and times in whole numbers', () => {
  expect(wholeMegabytes(574_041_195)).toBe(574)
  expect(receivedPercent(speechModel({ receivedBytes: 212_400_000 }))).toBe(37)
  expect(receivedPercent(speechModel({ sizeBytes: 0 }))).toBe(0)
  expect(phraseSeconds(readyModel())).toBe(2)
  expect(phraseSeconds(readyModel({ phraseMilliseconds: 300 }))).toBe(1)
})

test('writes down English when the chosen language is not offered', () => {
  expect(spokenLanguage('pt', ['en', 'pt'])).toBe('pt')
  expect(spokenLanguage('eo', ['en', 'pt'])).toBe('en')
})
