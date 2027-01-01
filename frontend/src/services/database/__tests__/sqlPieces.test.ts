import { expect, it } from 'vitest'
import { sqlPieces } from '../sqlPieces'

/** The pieces that have a color, as "kind:text". */
const coloured = (text: string) =>
  sqlPieces(text)
    .filter(({ kind }) => kind !== 'plain')
    .map(({ kind, text }) => `${kind}:${text}`)

it.each([
  ['SELECT id FROM orders', ['keyword:SELECT', 'keyword:FROM']],
  [
    "where a = 'it''s' or b=\"x\\\"y\"",
    ['keyword:where', "string:'it''s'", 'keyword:or', 'string:"x\\"y"'],
  ],
  ['limit 10 -- select\n, 2.5', ['keyword:limit', 'number:10', 'comment:-- select', 'number:2.5']],
  ['/* from\n */ `select` # where', ['comment:/* from\n */', 'comment:# where']],
  ['a--1', ['number:1']],
  ["'open", ["string:'open"]],
  ['order1 constructor', []],
])('colors %j', (text, want) => {
  expect(coloured(text)).toEqual(want)
  expect(
    sqlPieces(text)
      .map((piece) => piece.text)
      .join(''),
  ).toBe(text)
})
