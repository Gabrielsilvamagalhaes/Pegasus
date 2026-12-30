import { beforeEach, expect, test } from 'vitest'
import { bootOpening, type OpeningPage } from '../bootOpening'
import { createLocalOpeningStorage } from '../openingStorage'
import { rememberLook } from '../rememberLook'
import { FakeWebStorage } from './FakeOpening'

/** A page whose time passes with `wait`. */
class FakeOpeningPage implements OpeningPage {
  readonly document = document.implementation.createHTMLDocument()
  readonly storage = new FakeWebStorage()
  isCalm = false
  readonly done: string[] = []
  private timers: { at: number; callback: () => void }[] = []

  setTimeout(callback: () => void, at: number): void {
    this.timers.push({ at, callback })
  }

  wait(until: number): void {
    for (const { at, callback } of this.timers) if (at <= until) callback()
    this.timers = this.timers.filter(({ at }) => at > until)
  }

  reload(): void {
    this.done.push('reload')
  }

  close(): void {
    this.done.push('close')
  }
}

let page: FakeOpeningPage
const state = () => page.document.documentElement.dataset

beforeEach(() => {
  page = new FakeOpeningPage()
})

test('the wing opens for who never chose, and not with less motion or when it is off', () => {
  bootOpening(page)
  expect(state().opening).toBe('wing')
  page.isCalm = true
  bootOpening(page)
  expect(state().opening).toBe('calm')
  createLocalOpeningStorage(page.storage).save(false)
  bootOpening(page)
  expect(state().opening).toBe('off')
})

test('it has the colors that the window last had', () => {
  const last = document.createElement('div')
  last.style.setProperty('--surface', '#fdf6e3')
  last.dataset.material = 'glass'
  last.dataset.light = 'light'
  rememberLook(last, page.storage)()
  bootOpening(page)
  const { style } = page.document.documentElement
  expect(style.getPropertyValue('--surface')).toBe('#fdf6e3')
  expect(state()).toMatchObject({ material: 'glass', light: 'light' })
})

test('a look that cannot be read does not stop it', () => {
  page.storage.setItem('pegasus.look', '{')
  bootOpening(page)
  expect(state().opening).toBe('wing')
})

test('says that loading takes long, and then that it failed', () => {
  bootOpening(page)
  page.wait(1_900)
  expect(state().openingLoad).toBeUndefined()
  page.wait(2_000)
  expect(state().openingLoad).toBe('slow')
  page.wait(10_000)
  expect(state().openingLoad).toBe('failed')
})

test.each(['arriving', undefined])('says nothing once the window is there: %s', (phase) => {
  bootOpening(page)
  if (phase) state().opening = phase
  else delete state().opening
  page.wait(10_000)
  expect(state().openingLoad).toBeUndefined()
})

test('its buttons load the window again or close it', () => {
  bootOpening(page)
  page.document.body.innerHTML =
    '<div id="opening"><button name="reload-window"></button><button name="leave-window"></button></div><button id="other"></button>'
  for (const button of page.document.querySelectorAll('button')) button.click()
  expect(page.done).toEqual(['reload', 'close'])
})
