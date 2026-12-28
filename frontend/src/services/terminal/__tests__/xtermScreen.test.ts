import { expect, test } from 'vitest'
import { FakeBlockSurroundings } from '../blocks/__tests__/FakeBlockSurroundings'
import { openXtermScreen } from '../xtermScreen'

test('draws a terminal that reports typed text and releases its container', () => {
  const container = document.createElement('div')
  document.body.append(container)
  const typed: string[] = []

  const screen = openXtermScreen(container, new FakeBlockSurroundings())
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
  const screen = openXtermScreen(container, new FakeBlockSurroundings())
  await new Promise<void>((resolve) => screen.write(new TextEncoder().encode('hello'), resolve))
  screen.dispose()
})

test('pastes as typed input and takes shortcuts away from the shell', () => {
  const container = document.createElement('div')
  document.body.append(container)
  const typed: string[] = []
  const shortcuts: string[] = []
  const screen = openXtermScreen(container, new FakeBlockSurroundings())
  screen.onInput((bytes) => typed.push(new TextDecoder().decode(bytes)))
  screen.onShortcut((shortcut) => shortcuts.push(shortcut))
  screen.setFontSize(20)
  const keys = { key: 'V', ctrlKey: true, shiftKey: true }
  container.querySelector('textarea')?.dispatchEvent(new KeyboardEvent('keydown', keys))
  screen.paste('ls -la')
  expect(shortcuts).toEqual(['paste'])
  expect(typed).toEqual(['ls -la'])
  expect(screen.selection()).toBe('')
  screen.dispose()
})
