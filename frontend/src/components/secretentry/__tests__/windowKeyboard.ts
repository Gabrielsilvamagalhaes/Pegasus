import { flushPromises } from '@vue/test-utils'
import { vi } from 'vitest'
import type { Component } from 'vue'
import { type MountedHosts, mountHosts } from '../../hosts/__tests__/mountHosts'

/** The time a test controls. Call it in `beforeEach`. */
export function useControlledTime(): void {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
}

/** Lets time pass, by default enough for the user to be seen as not typing. */
export async function wait(milliseconds = 1500): Promise<void> {
  await vi.advanceTimersByTimeAsync(milliseconds)
  await flushPromises()
}

function insertText(target: EventTarget | null, key: string): void {
  if (!(target instanceof HTMLInputElement)) return
  if (key === 'Enter') target.form?.requestSubmit()
  else {
    target.value += key
    target.dispatchEvent(new Event('input', { bubbles: true }))
  }
}

/**
 * Presses a key where the browser would send it: on whatever has the focus, or
 * else on the document. The key acts only if nothing stopped it.
 */
export async function pressDown(key: string, shiftKey = false): Promise<void> {
  const focused = document.activeElement
  const target = focused && focused !== document.body ? focused : document
  const pressed = new KeyboardEvent('keydown', { key, shiftKey, bubbles: true, cancelable: true })
  target.dispatchEvent(pressed)
  if (!pressed.defaultPrevented) insertText(target, key)
  await flushPromises()
}

/** Types on the window, wherever the focus is. `\n` is Enter. */
export async function typeKeys(text: string): Promise<void> {
  for (const letter of text) {
    const key = letter === '\n' ? 'Enter' : letter
    await pressDown(key)
    document.dispatchEvent(new KeyboardEvent('keyup', { key, bubbles: true }))
  }
}

/** Points at an element and clicks it, as a mouse does. */
export async function pointAt({ wrapper }: MountedHosts, selector: string): Promise<void> {
  const element = wrapper.get<HTMLElement>(selector).element
  element.dispatchEvent(new Event('pointerdown', { bubbles: true }))
  if (element.matches('input, button:not(:disabled)')) element.focus()
  element.click()
  await flushPromises()
  await vi.advanceTimersByTimeAsync(1)
}

/** Gives a fake terminal the textarea a real one reads the keyboard from. */
function wireTerminalInput({ wrapper, screens }: MountedHosts): HTMLTextAreaElement {
  const [screen] = screens
  if (!screen) throw new Error('no terminal on screen; expected an open tab')
  const input = document.createElement('textarea')
  wrapper.get('.screen').element.append(input)
  input.addEventListener('keydown', ({ key }) => screen.type(key === 'Enter' ? '\r' : key))
  screen.focus = () => input.focus()
  screen.focus()
  return input
}

/**
 * A window with the tab of the host `b` open, whose terminal has the keyboard.
 * `terminals` is false when `layer` brings the workspace itself.
 */
export async function mountOpenTab(layer?: Component, terminals = true) {
  const mounted = await mountHosts(undefined, layer, terminals)
  await mounted.click('[data-host=b] [name=connect]')
  mounted.credentials.succeed('b')
  await flushPromises()
  const terminalInput = wireTerminalInput(mounted)
  await wait()
  return { ...mounted, terminalInput }
}
