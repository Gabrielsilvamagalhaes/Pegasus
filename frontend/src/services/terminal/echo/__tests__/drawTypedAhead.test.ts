import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import type { CommandMark } from '../../../../types/terminal/commandMark'
import { FakeBlockSurroundings } from '../../blocks/__tests__/FakeBlockSurroundings'
import { openXtermScreen } from '../../xtermScreen'

const prompt: CommandMark = { offset: 0, kind: 'prompt', exitCode: 0, directory: '/' }
let now = 0

beforeEach(() => {
  now = 0
  vi.spyOn(performance, 'now').mockImplementation(() => now)
})
afterEach(() => {
  vi.restoreAllMocks()
  document.body.replaceChildren()
})

async function slowServerFixture() {
  const container = document.createElement('div')
  document.body.append(container)
  const screen = openXtermScreen(container, new FakeBlockSurroundings())
  const print = (text: string, marks: CommandMark[] = []) => {
    now += 200
    return new Promise<void>((resolve) =>
      screen.write(new TextEncoder().encode(text), resolve, marks),
    )
  }
  const layer = () => container.querySelector<HTMLElement>('.typed-ahead')
  const shown = () => (layer()?.hidden ? '' : layer()?.textContent?.trimEnd())
  await print('$ ', [prompt])
  await print('')
  screen.paste('l')
  await print('l')
  return { screen, print, shown, layer }
}

test('shows a key before a slow server echoes it', async () => {
  const { screen, print, shown } = await slowServerFixture()
  screen.paste('s')
  expect(shown()).toBe('s')
  await print('s')
  expect(shown()).toBe('')
})

test('never shows what is typed at a question of a program', async () => {
  const { screen, print, shown } = await slowServerFixture()
  await print('\r\nPassword: ', [{ offset: 0, kind: 'line_started' }])
  screen.paste('hunter2')
  expect(shown()).toBe('')
})

test('goes with the terminal', async () => {
  const { screen, layer } = await slowServerFixture()
  screen.dispose()
  expect(layer()).toBeNull()
})

test('goes on after the shell wrote a space over a deleted character', async () => {
  const { screen, print, shown } = await slowServerFixture()
  await print('\b \b')
  screen.paste('x')
  expect(shown()).toBe('x')
})
