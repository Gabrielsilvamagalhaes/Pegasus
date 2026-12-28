import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { type EffectScope, effectScope } from 'vue'
import { useSearchShortcut } from '../useSearchShortcut'

let scope: EffectScope
let opened: number

beforeEach(() => {
  setActivePinia(createPinia())
  opened = 0
  scope = effectScope()
  scope.run(() =>
    useSearchShortcut(() => {
      opened += 1
    }),
  )
})
afterEach(() => {
  scope.stop()
  document.body.innerHTML = ''
})

/** Presses the shortcut in an element, as the terminal is one, and says who got the key. */
function pressIn(element: HTMLElement, init: KeyboardEventInit = {}): boolean {
  let reached = false
  element.addEventListener('keydown', () => {
    reached = true
  })
  const keys = { key: 'P', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }
  element.dispatchEvent(new KeyboardEvent('keydown', { ...keys, ...init }))
  return reached
}

const terminal = () => document.body.appendChild(document.createElement('div'))

test('Ctrl+Shift+P opens the search and does not reach the terminal', () => {
  expect(pressIn(terminal())).toBe(false)
  expect(opened).toBe(1)
})

test.each<KeyboardEventInit>([{ shiftKey: false }, { altKey: true }, { key: 'O' }])(
  'other keys (%o) go to the terminal',
  (init) => {
    expect(pressIn(terminal(), init)).toBe(true)
    expect(opened).toBe(0)
  },
)

test('an open dialog goes first', () => {
  document.body.innerHTML = '<dialog open></dialog>'
  pressIn(terminal())
  expect(opened).toBe(0)
})

test('nothing listens after its owner is gone', () => {
  scope.stop()
  expect(pressIn(terminal())).toBe(true)
  expect(opened).toBe(0)
})
