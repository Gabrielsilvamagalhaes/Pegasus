import { beforeEach, expect, test } from 'vitest'
import { createLocalThemeStorage } from '../themeStorage'
import { ownTheme } from './ownThemeFixture'

beforeEach(() => localStorage.clear())

test('gives back what it saved', () => {
  const themes = { chosen: 'own-1', own: [ownTheme()] }
  createLocalThemeStorage(localStorage).save(themes)
  expect(createLocalThemeStorage(localStorage).load()).toEqual(themes)
})

test('keeps that a theme is of glass, and no other material', () => {
  const own = [ownTheme({ material: 'glass' }), { ...ownTheme({ id: 'own-2' }), material: 'wood' }]
  localStorage.setItem('pegasus.themes', JSON.stringify({ chosen: 'own-1', own }))
  const loaded = createLocalThemeStorage(localStorage).load()
  expect(loaded.own.map(({ material }) => material)).toEqual(['glass', undefined])
})

test('starts with the theme of Pegasus', () => {
  expect(createLocalThemeStorage(localStorage).load()).toEqual({ chosen: 'pegasus', own: [] })
})

test.each([
  ['a color that is none', { window: { ...ownTheme().window, text: 'red' } }],
  ['a color that is missing', { terminal: {} }],
  ['a name that is no text', { name: 7 }],
])('leaves out a theme with %s', (_, broken) => {
  const own = [{ ...ownTheme(), ...broken }, ownTheme({ id: 'own-2' })]
  localStorage.setItem('pegasus.themes', JSON.stringify({ chosen: 'nord', own }))
  const loaded = createLocalThemeStorage(localStorage).load()
  expect(loaded.own.map(({ id }) => id)).toEqual(['own-2'])
  expect(loaded.chosen).toBe('nord')
})
