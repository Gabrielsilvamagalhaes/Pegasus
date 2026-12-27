import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { type EffectScope, effectScope } from 'vue'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { useSecretKeyboardGuard } from '../useSecretKeyboardGuard'

const entry = { id: 'q1', name: 'db-1' }
let scope: EffectScope
beforeEach(() => {
  setActivePinia(createPinia())
  scope = effectScope()
  scope.run(() => useSecretKeyboardGuard())
})
afterEach(() => {
  scope.stop()
  document.body.innerHTML = ''
})

/** Sends an event to `target` and says whether it arrived and could act. */
function arrives(type: string, target: EventTarget): boolean {
  let arrived = false
  target.addEventListener(type, () => (arrived = true), { once: true })
  const event = type.startsWith('key')
    ? new KeyboardEvent(type, { key: 'x', bubbles: true, cancelable: true })
    : new Event(type, { bubbles: true, cancelable: true })
  target.dispatchEvent(event)
  return arrived && !event.defaultPrevented
}

test.each(['keydown', 'keypress', 'keyup', 'beforeinput', 'paste'])('%s goes nowhere', (type) => {
  const field = document.body.appendChild(document.createElement('textarea'))
  const entries = useSecretEntryStore()
  expect(arrives(type, field)).toBe(true)
  entries.interrupt(entry)
  expect(arrives(type, field)).toBe(false)
  expect(arrives(type, document)).toBe(false)
  scope.stop()
  expect(arrives(type, field)).toBe(true)
})

test('only the layer on screen gets keys', () => {
  document.body.innerHTML = '<div><form data-secret-layer><input></form></div><input id="other">'
  const own = document.querySelector('form input') as HTMLInputElement
  const other = document.querySelector('#other') as HTMLInputElement
  useSecretEntryStore().open(entry, 'window')
  expect([arrives('keydown', own), arrives('keydown', other)]).toEqual([true, false])
  other.focus()
  expect(document.activeElement).not.toBe(other)
  document.querySelector('div')?.setAttribute('inert', '')
  document.dispatchEvent(new KeyboardEvent('keyup', { key: 'x' }))
  expect(arrives('keydown', other)).toBe(true)
})

// Regression for issue #18 (f27): Enter still being typed for the secret must not
// press Continue, even when that has the focus. Only the pointer does.
test('an interruption takes the keys of its own button too', () => {
  document.body.innerHTML = '<div data-secret-layer><button>Continue</button></div>'
  const button = document.querySelector('button') as HTMLButtonElement
  const entries = useSecretEntryStore()
  entries.interrupt(entry)
  button.focus()
  for (const type of ['keydown', 'keypress', 'keyup']) expect(arrives(type, button)).toBe(false)
  expect(entries.interrupted).not.toBeNull()
  button.click()
  expect(entries.interrupted).toBeNull()
})
