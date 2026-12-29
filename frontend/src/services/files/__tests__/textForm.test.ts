import { expect, test } from 'vitest'
import { readTextForm, writeTextForm } from '../textForm'

test.each([
  ['a\nb\n', 'a\nb\n'],
  ['a\nb', 'a\nb'],
  ['a\r\nb\r\n', 'a\nb\n'],
  ['\uFEFFa\r\nb', 'a\nb'],
  ['a\r\nb\nc\r', 'a\r\nb\nc\r'],
  ['', ''],
  ['\uFEFF', ''],
])('edits %j as %j and gives it back as it was', (text, body) => {
  const read = readTextForm(text)
  expect(read.body).toBe(body)
  expect(writeTextForm(read.body, read.form)).toBe(text)
})

test('a new line gets the line end of the others', () => {
  const { body, form } = readTextForm('a\r\nb')
  expect(writeTextForm(`${body}\nc`, form)).toBe('a\r\nb\r\nc')
})
