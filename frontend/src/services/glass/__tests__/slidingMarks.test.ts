import { beforeEach, expect, test } from 'vitest'
import { lightRow, placeThumbs } from '../slidingMarks'
import { placedElement, placeElement } from './placedElement'

const box = { x: 20, y: 60, width: 240, height: 32 }

beforeEach(() => {
  document.body.innerHTML = ''
})

test('the thumb goes under what is chosen, and knows where to', () => {
  const group = placedElement(
    '<fieldset data-glass-thumb><button aria-pressed="true"></button><button aria-pressed="false"></button></fieldset>',
    box,
  )
  const [first, second] = group.querySelectorAll('button')
  if (!first || !second) throw new Error('no buttons; expected two')
  placeElement(first, { ...box, x: 22, width: 116 })
  placeElement(second, { ...box, x: 140, width: 118 })
  placeThumbs(document)
  expect(group.hasAttribute('data-glass-chosen')).toBe(true)
  expect(group.style.getPropertyValue('--thumb-left')).toBe('2px')
  expect(group.style.getPropertyValue('--thumb-right')).toBe('122px')
  first.setAttribute('aria-pressed', 'false')
  second.setAttribute('aria-pressed', 'true')
  placeThumbs(document)
  expect(group.dataset.glassGo).toBe('right')
  expect(group.style.getPropertyValue('--thumb-left')).toBe('120px')
})

// The settings grow from 97% as they open, and the line reached under the next tab.
test('the thumb fits what is chosen in a window that still grows', () => {
  const group = placedElement(
    '<div data-glass-thumb="line"><button aria-selected="true"></button></div>',
    box,
  )
  const chosen = group.querySelector('button')
  if (!chosen) throw new Error('no button; expected one')
  placeElement(group, { x: 20, y: 60, width: 485, height: 32 }, 0.97)
  placeElement(chosen, { x: 117, y: 60, width: 97, height: 32 }, 0.97)
  placeThumbs(document)
  expect(group.style.getPropertyValue('--thumb-left')).toBe('100px')
  expect(group.style.getPropertyValue('--thumb-right')).toBe('300px')
})

test('nothing chosen shows no thumb', () => {
  const group = placedElement(
    '<div data-glass-thumb><button aria-selected="false"></button></div>',
    box,
  )
  placeThumbs(document)
  expect(group.hasAttribute('data-glass-chosen')).toBe(false)
})

test('the light runs along the rows of one list, and goes out beside them', () => {
  const list = placedElement('<ul data-glass-rows="li"><li><b></b></li><li></li></ul>', box)
  const [first, second] = list.querySelectorAll('li')
  if (!first || !second) throw new Error('no rows; expected two')
  placeElement(first, { ...box, y: 64 })
  placeElement(second, { ...box, y: 97 })
  lightRow(document, first.querySelector('b'))
  expect(list.dataset.glassLit).toBe('still')
  expect(list.style.getPropertyValue('--row-top')).toBe('4px')
  lightRow(document, first)
  expect(list.dataset.glassLit).toBe('still')
  lightRow(document, second)
  expect(list.dataset.glassLit).toBe('moving')
  expect(list.style.getPropertyValue('--row-top')).toBe('37px')
  lightRow(document, document.body)
  expect(list.dataset.glassLit).toBeUndefined()
})
