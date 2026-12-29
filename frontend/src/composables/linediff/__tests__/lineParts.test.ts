import { expect, test } from 'vitest'
import { lineParts } from '../lineParts'

test.each([
  ['plain text', '\tlisten 80;', ['\tlisten 80;']],
  ['nothing', '', []],
  ['a character that turns the text around', 'a\u202Eb', ['a', '[\\u{202e}]', 'b']],
  ['a carriage return', 'a\r', ['a', '[\\r]']],
  ['a space that is not one', '\u00A0a', ['[\\u{a0}]', 'a']],
  ['an escape', '\u001B[1m', ['[\\u{1b}]', '[1m']],
])('shows %s', (_, line, shown) => {
  expect(lineParts(line).map(({ text, marked }) => (marked ? `[${text}]` : text))).toEqual(shown)
})
