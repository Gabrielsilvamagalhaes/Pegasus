import { afterEach, expect, test, vi } from 'vitest'
import type { CommandMark } from '../../../../types/terminal/commandMark'
import { openXtermScreen } from '../../xtermScreen'
import { copyResultTime } from '../copyButton'
import { FakeBlockSurroundings } from './FakeBlockSurroundings'

afterEach(() => document.body.replaceChildren())

/** Text to print, or a mark at that point. */
type Part = string | [CommandMark['kind'], number?]

function openFixture() {
  const container = document.createElement('div')
  document.body.append(container)
  const surroundings = new FakeBlockSurroundings()
  const screen = openXtermScreen(container, surroundings)
  const play = async (...parts: Part[]) => {
    let text = ''
    const marks: CommandMark[] = []
    for (const part of parts) {
      if (typeof part === 'string') text += part
      else {
        const [kind, exitCode = null] = part
        marks.push({ offset: text.length, kind, exitCode, directory: '' })
      }
    }
    await new Promise<void>((resolve) =>
      screen.write(new TextEncoder().encode(text), resolve, marks),
    )
    await new Promise((resolve) => requestAnimationFrame(resolve))
  }
  const grounds = () =>
    [...container.querySelectorAll('.block-ground')].map(({ className }) => className)
  const labels = () =>
    [...container.querySelectorAll('.block-labels')].map(({ textContent }) => textContent)
  return { container, surroundings, screen, play, grounds, labels }
}

test('draws failed blocks and those of the agent', async () => {
  const { play, grounds, labels } = openFixture()
  await play(['prompt', 0], '$ ls /x\r\n', ['line_started'], 'no such file\r\n', ['prompt', 2])
  await play('$ id\r\n', ['command_started'], '0\r\n', ['command_ended', 4], ['prompt', 0], '$ ')
  expect(grounds()).toEqual(['block-ground failed', 'block-ground failed agent', 'block-ground'])
  expect(labels()).toEqual(['Copy outputExit code 2', 'Copy outputAgentExit code 4', ''])
})

test('draws nothing without marks', async () => {
  const { play, grounds } = openFixture()
  await play('$ ls\r\nfile\r\n$ ')
  expect(grounds()).toEqual([])
})

test('hides the blocks on the alternate screen', async () => {
  const { play, grounds } = openFixture()
  await play(['prompt', 0], '$ less x\r\n', ['line_started'], '\x1b[?1049h')
  expect(grounds()).toEqual([])
  await play('\x1b[?1049l', ['prompt', 0], '$ ')
  expect(grounds()).toHaveLength(2)
})

test.each([
  ['clear', '\x1b[H\x1b[2J\x1b[3J'],
  ['reset', '\x1bc'],
])('starts again after %s', async (_, sequence) => {
  const { play, labels } = openFixture()
  await play(['prompt', 0], '$ false\r\n', ['line_started'], ['prompt', 1], '$ clear\r\n')
  await play(['line_started'], sequence, ['prompt', 0], '$ ')
  expect(labels()).toEqual([''])
  await play('false\r\n', ['line_started'], ['prompt', 1], '$ ')
  expect(labels()).toEqual(['Exit code 1', ''])
})

test('copies the output and leaves the keyboard to the terminal', async () => {
  const { container, screen, surroundings, play } = openFixture()
  const typed: Uint8Array[] = []
  screen.onInput((bytes) => typed.push(bytes))
  await play(['prompt', 0], '$ ls\r\n', ['line_started'], 'a\r\nb\r\n', ['prompt', 0], '$ ')
  const button = container.querySelector<HTMLButtonElement>('[name=copy-output]')
  const press = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
  button?.dispatchEvent(press)
  button?.click()
  expect(surroundings.copied).toEqual(['a\nb'])
  expect([press.defaultPrevented, typed.length]).toEqual([true, 0])
})

test('says that it copied, with a light on the output, and then offers it again', async () => {
  const { container, surroundings, play } = openFixture()
  await play(['prompt', 0], '$ ls\r\n', ['line_started'], 'a\r\n', ['prompt', 0], '$ ')
  // Only now: xterm.js writes with timers too.
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  try {
    const button = container.querySelector<HTMLButtonElement>('[name=copy-output]')
    const click = async () => {
      button?.click()
      await Promise.resolve()
      await Promise.resolve()
      return [button?.textContent, container.querySelectorAll('.block-copy-light').length]
    }
    expect(await click()).toEqual(['Copied', 1])
    vi.advanceTimersByTime(copyResultTime - 1)
    // Another click starts over, and leaves one light.
    expect(await click()).toEqual(['Copied', 1])
    vi.advanceTimersByTime(copyResultTime - 1)
    expect(button?.textContent).toBe('Copied')
    vi.advanceTimersByTime(1)
    expect(button?.textContent).toBe('Copy output')
    expect(container.querySelector('.block-copy-light')).toBeNull()
    surroundings.isClipboardBroken = true
    expect(await click()).toEqual(['Could not copy', 0])
  } finally {
    vi.useRealTimers()
  }
})

test('copies what a command printed so far, once it printed something', async () => {
  const { container, surroundings, play, labels } = openFixture()
  const button = () => container.querySelector<HTMLButtonElement>('[name=copy-output]')
  await play(['prompt', 0], '$ tail -f x\r\n', ['line_started'])
  expect(labels()).toEqual([''])
  await play('a\r\nb')
  // Without a mark the blocks follow what xterm.js draws, a frame later.
  await vi.waitFor(() => expect(labels()).toEqual(['Copy so far']))
  await play('c\r\n')
  button()?.click()
  await play('d\r\n', ['prompt', 0], '$ ')
  button()?.click()
  expect(surroundings.copied).toEqual(['a\nbc', 'a\nbc\nd'])
  expect(labels()[0]).toBe('Copy output')
})

test('keeps the light off the line of the command', async () => {
  const { container, play } = openFixture()
  const element = container.querySelector('.xterm-screen') as HTMLElement
  element.getBoundingClientRect = () => new DOMRect(0, 0, 800, 240)
  await play(['prompt', 0], '$ a\r\n', ['line_started'], 'a\r\n', ['prompt', 0], '$ ')
  const tops = [...container.querySelectorAll<HTMLElement>('.block-ground')].map(({ style }) =>
    style.getPropertyValue('--output-top'),
  )
  expect(tops).toEqual(['10px', '0px'])
})

test('offers the button of the block under the pointer', async () => {
  const { container, play, grounds } = openFixture()
  const element = container.querySelector('.xterm-screen') as HTMLElement
  // 24 rows of 10 pixels: happy-dom has no layout.
  element.getBoundingClientRect = () => new DOMRect(0, 0, 800, 240)
  await play(['prompt', 0], '$ a\r\n', ['line_started'], 'a\r\n', ['prompt', 0], '$ ')
  const pointAt = async (type: string, init: MouseEventInit) => {
    container.dispatchEvent(new MouseEvent(type, init))
    await new Promise((resolve) => requestAnimationFrame(resolve))
    return grounds()
  }
  expect(await pointAt('mousemove', { clientY: 15 })).toEqual(['block-ground hot', 'block-ground'])
  // A button is down while text is selected.
  expect(await pointAt('mousemove', { clientY: 15, buttons: 1 })).not.toContain('block-ground hot')
  expect(await pointAt('mousemove', { clientY: 25 })).toEqual(['block-ground', 'block-ground hot'])
  expect(await pointAt('mouseleave', {})).toEqual(['block-ground', 'block-ground'])
})

test('removes the layers with the terminal', async () => {
  const { container, screen, play } = openFixture()
  await play(['prompt', 0], '$ ')
  screen.dispose()
  expect(container.querySelector('.block-layer')).toBeNull()
})

// Marks of xterm.js work on the alternate screen too, where they mean other lines.
test('a prompt on the alternate screen makes no block', async () => {
  const { play, grounds } = openFixture()
  await play(['prompt', 0], '$ less x\r\n', ['line_started'], '\x1b[?1049h', ['prompt', 0], '$ ')
  await play(['line_started'], 'x\r\n', '\x1b[?1049l')
  expect(grounds()).toEqual([])
})

// Every measure between two moves costs a layout of the page, and a scroll moves them all.
test('measures the labels of a block once, however often it moves', async () => {
  const { play } = openFixture()
  const measured = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get')
  const isLabels = (element: unknown) => (element as HTMLElement).className.includes('block-labels')
  await play(['prompt', 0], '$ a\r\n', ['line_started'], 'a\r\n', ['prompt', 0], '$ ')
  const first = measured.mock.contexts.filter(isLabels).length
  await play('x')
  await play('y')
  expect(measured.mock.contexts.filter(isLabels).length).toBe(first)
  measured.mockRestore()
})

test('tells that a command ran when the session was lost, and takes the next one', async () => {
  const { play, screen, grounds } = openFixture()
  const heard: unknown[] = []
  const describe = (running: unknown) => {
    heard.push(running)
    return ['Lost.']
  }
  await play(['prompt', 0], '$ make\r\n', ['line_started'], 'building')
  await screen.startOver(describe)
  await play(['prompt', 0], '$ ')
  await screen.startOver(describe)
  // Without a history of commands nobody knows the name of it.
  expect(heard).toEqual([{ command: '' }, null])
  expect(grounds()[0]).toBe('block-ground')
})

test('takes no keys while its session is gone', () => {
  const { container, screen } = openFixture()
  const typed: string[] = []
  screen.onInput((bytes) => typed.push(new TextDecoder().decode(bytes)))
  const press = () =>
    container
      .querySelector('textarea')
      ?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 13 }))
  screen.setInputOn(false)
  press()
  screen.setInputOn(true)
  press()
  expect(typed).toEqual(['\r'])
  expect(screen.size()).toEqual({ columns: 80, rows: 24 })
})
