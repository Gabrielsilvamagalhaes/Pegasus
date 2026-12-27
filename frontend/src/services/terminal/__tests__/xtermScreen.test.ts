import { expect, test } from 'vitest'
import { openXtermScreen } from '../xtermScreen'

test('draws a terminal that reports typed text and releases its container', () => {
  const container = document.createElement('div')
  document.body.append(container)
  const typed: string[] = []

  const screen = openXtermScreen(container)
  screen.onInput((bytes) => typed.push(new TextDecoder().decode(bytes)))
  const keyboard = container.querySelector('textarea')
  keyboard?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 13 }))
  expect(typed).toEqual(['\r'])

  screen.dispose()
  expect(container.querySelector('.xterm')).toBeNull()
})

test('confirms output once it is parsed', async () => {
  const container = document.createElement('div')
  document.body.append(container)
  const screen = openXtermScreen(container)
  await new Promise<void>((resolve) => screen.write(new TextEncoder().encode('hello'), resolve))
  screen.dispose()
})
