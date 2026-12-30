import { beforeEach, expect, test } from 'vitest'
import { shownPanes } from '../paneElements'
import { placedElement } from './placedElement'

const main = { x: 277, y: 49, width: 912, height: 740 }

beforeEach(() => {
  document.body.innerHTML = ''
})

test('finds what shows, with its kind and tone', () => {
  placedElement('<button data-glass="cap" data-glass-tone="danger"></button>', {
    x: 9,
    y: 9,
    width: 118,
    height: 32,
  })
  placedElement('<aside data-glass="side"></aside>', { x: 0, y: 0, width: 0, height: 0 })
  placedElement('<div data-glass="content" style="visibility: hidden"></div>', main)
  const panes = shownPanes(document)
  expect(panes).toHaveLength(1)
  expect(panes[0]).toMatchObject({ kind: 'cap', isDanger: true, rect: { width: 118 } })
})

test('a terminal goes on under its bar, and takes the place of the workspace', () => {
  const workspace = placedElement('<main data-glass="content"></main>', main)
  placedElement(
    '<div class="terminal" data-glass="content" data-glass-join></div>',
    { ...main, height: 700 },
    workspace,
  )
  placedElement('<div class="bar"></div>', { ...main, y: 749, height: 40 }, workspace)
  const panes = shownPanes(document)
  expect(panes.map(({ element, rect }) => [element.className, rect])).toEqual([['terminal', main]])
})

test('what is in a dialog above the header is not on its ground', () => {
  const dialog = placedElement('<div class="over-modal"></div>', main)
  placedElement(
    '<button data-glass="cap"></button>',
    { x: 9, y: 9, width: 118, height: 32 },
    dialog,
  )
  expect(shownPanes(document)).toEqual([])
})
