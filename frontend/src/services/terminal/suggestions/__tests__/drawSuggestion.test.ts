import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import type { ShortcutAction } from '../../../../types/shortcuts/shortcut'
import type { CommandMark } from '../../../../types/terminal/commandMark'
import { defaultShortcuts, shortcutActions } from '../../../shortcuts/defaultShortcuts'
import { combinationOf, type PressedKeys } from '../../../shortcuts/keyCombination'
import { FakeBlockSurroundings } from '../../blocks/__tests__/FakeBlockSurroundings'
import { openXtermScreen } from '../../xtermScreen'
import type { UsedCommands } from '../drawSuggestion'

const promptText = 'me@web:~$ '
const lineStarted: CommandMark = { offset: 0, kind: 'line_started' }
let now = 0

beforeEach(() => {
  now = 10_000
  vi.spyOn(performance, 'now').mockImplementation(() => now)
})
afterEach(() => {
  vi.restoreAllMocks()
  document.body.replaceChildren()
})

/** The commands of a server, which knows some already. */
class FakeUsedCommands implements UsedCommands {
  readonly ran: string[] = []
  constructor(private readonly known: readonly string[]) {}
  bestFirst = () => this.known
  onRun = (command: string) => {
    this.ran.push(command)
  }
}

function promptMark(more: Partial<CommandMark & { kind: 'prompt' }> = {}): CommandMark {
  return { offset: 0, kind: 'prompt', exitCode: 0, directory: '/', ...more }
}

/** Reads the shortcuts that Pegasus comes with. */
function readKeys(pressed: PressedKeys): ShortcutAction | null {
  const combination = combinationOf(pressed) ?? ''
  return shortcutActions.find((action) => defaultShortcuts[action].includes(combination)) ?? null
}

function openScreen(known: readonly string[]) {
  const container = document.createElement('div')
  document.body.append(container)
  const commands = new FakeUsedCommands(known)
  const surroundings = Object.assign(new FakeBlockSurroundings(), { commands })
  const screen = openXtermScreen(container, surroundings)
  const sent: string[] = []
  screen.onInput((typed) => sent.push(new TextDecoder().decode(typed)))
  screen.onShortcut(readKeys, () => {})
  return { container, commands, screen, sent }
}

async function shellFixture({ known = ['docker ps -a'], delay = 200 } = {}) {
  const { container, commands, screen, sent } = openScreen(known)
  const print = (text: string, marks: CommandMark[] = []) =>
    new Promise<void>((resolve) => screen.write(new TextEncoder().encode(text), resolve, marks))
  const type = async (text: string, echo = text) => {
    screen.paste(text)
    now += delay
    await print(echo)
  }
  const drawPrompt = async (mark = promptMark()) => {
    await print(promptText, [mark])
    now += 5000
  }
  const run = async (command: string, exitCode = 0, output = '') => {
    await type(command)
    await type('\r', '\r\n')
    await print(output, [lineStarted])
    await drawPrompt(promptMark({ exitCode }))
  }
  const shown = () => {
    const layer = container.querySelector<HTMLElement>('.suggestion')
    return layer?.hidden ? '' : layer?.textContent
  }
  const press = (key: string, more: KeyboardEventInit = {}) => {
    const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more })
    container.querySelector('textarea')?.dispatchEvent(event)
  }
  await drawPrompt()
  return { container, screen, commands, sent, print, type, run, drawPrompt, shown, press }
}

test('shows the rest of an earlier command, also before the echo', async () => {
  const { screen, type, shown } = await shellFixture()
  expect(shown()).toBe('')
  await type('do')
  expect(shown()).toBe('cker ps -a')
  screen.paste('c')
  expect(shown()).toBe('ker ps -a')
  screen.paste('x')
  expect(shown()).toBe('')
})

test.each(['ArrowRight', 'Tab'])('%s types the rest and runs nothing', async (key) => {
  const { type, press, sent, shown } = await shellFixture()
  await type('do')
  press(key)
  expect(sent.join('')).toBe('docker ps -a')
  expect(shown()).toBe('')
})

test.each([
  ['without a suggestion', 'x', {}],
  ['with another key', 'do', { ctrlKey: true }],
])('the right arrow belongs to the shell %s', async (_, line, more) => {
  const { type, press, sent } = await shellFixture()
  await type(line)
  press('ArrowRight', { keyCode: 39, ...more })
  expect(sent.join('')).not.toContain('cker')
  expect(sent.length).toBe(2)
})

test.each([
  ['Tab without a suggestion', 'x', {}],
  ['Shift+Tab with one', 'do', { shiftKey: true }],
])('%s asks the shell to complete', async (_, line, more) => {
  const { type, press, sent } = await shellFixture()
  await type(line)
  press('Tab', { keyCode: 9, ...more })
  expect(sent).toEqual([line, '\t'])
})

test('Shift+Tab without a suggestion stays what it is for a program', async () => {
  const { press, sent } = await shellFixture()
  press('Tab', { keyCode: 9, shiftKey: true })
  expect(sent).toEqual(['\x1b[Z'])
})

test('suggests nothing while the shell changes the line, nor inside of it', async () => {
  const { screen, type, print, shown } = await shellFixture()
  await type('doc')
  screen.paste('\x7f')
  expect(shown()).toBe('')
  now += 1000
  await print('\b \b')
  expect(shown()).toBe('cker ps -a')
  await print('\b')
  expect(shown()).toBe('')
})

test('remembers a line that ran, as the shell completed it', async () => {
  const { commands, type, run, print, drawPrompt } = await shellFixture()
  await run('df -h', 0, 'Filesystem\r\n')
  await type('ls /s')
  await type('\t', 'rv/')
  await type('\r', '\r\n')
  await print('app\r\n', [lineStarted])
  await drawPrompt()
  expect(commands.ran).toEqual(['df -h', 'ls /srv/'])
})

test('remembers a line of more than one row', async () => {
  const { commands, run } = await shellFixture()
  const command = `echo ${'abc '.repeat(60)}end`
  await run(command)
  expect(commands.ran).toEqual([command])
})

test('never remembers what is typed at a question of a program', async () => {
  const { commands, type, print, drawPrompt } = await shellFixture()
  await type('sudo id')
  await type('\r', '\r\n')
  await print('Password: ', [lineStarted])
  await type('hunter2', '')
  await type('\r', '\r\n')
  now += 5000
  await drawPrompt()
  expect(commands.ran).toEqual(['sudo id'])
})

test('forgets a line that the shell has no command for', async () => {
  const { commands, run } = await shellFixture()
  await run('hunter2', 127, 'hunter2: command not found\r\n')
  await run('')
  expect(commands.ran).toEqual([])
})

test('knows no line when something was typed before the prompt', async () => {
  const { commands, run, print, drawPrompt, type, shown } = await shellFixture()
  await print('', [lineStarted])
  await type('sleep')
  now += 5000
  await drawPrompt(promptMark({ mayHaveInput: true }))
  await type('do')
  expect(shown()).toBe('')
  await run('cker')
  expect(commands.ran).toEqual([])
})

test('knows the line at a first prompt, where the shell cannot tell of input', async () => {
  const { commands, run, drawPrompt } = await shellFixture()
  await drawPrompt(promptMark({ mayHaveInput: true }))
  await run('df -h')
  expect(commands.ran).toEqual(['df -h'])
})

test('knows the next line again, however soon its prompt comes', async () => {
  const { commands, screen, print, type, run, drawPrompt } = await shellFixture()
  await print('', [lineStarted])
  await type('x')
  await drawPrompt(promptMark({ mayHaveInput: true }))
  screen.paste('ls')
  screen.paste('\r')
  await print('ls\r\n')
  await print('', [lineStarted])
  await drawPrompt()
  await run('df -h')
  expect(commands.ran).toEqual(['df -h'])
})

test('knows no line when a key was on its way as the prompt came', async () => {
  const { commands, screen, print, run } = await shellFixture()
  await print('\r\n', [lineStarted])
  screen.paste('l')
  await print(promptText, [promptMark()])
  await print('l')
  await run('s')
  expect(commands.ran).toEqual([])
})

test('does not remember a command of several lines', async () => {
  const { commands, type, print, drawPrompt } = await shellFixture()
  await type('for a in b; do')
  await type('\r', '\r\n> ')
  await type('done')
  await type('\r', '\r\n')
  await print('', [lineStarted])
  await drawPrompt()
  expect(commands.ran).toEqual([])
})

test('cuts a suggestion at the end of the row, and goes with the terminal', async () => {
  const { container, screen, type, shown } = await shellFixture({
    known: [`echo ${'a'.repeat(200)}`],
  })
  await type('ec')
  expect(shown()).toMatch(/^ho a+…$/)
  expect(shown()?.length).toBe(80 - promptText.length - 2)
  screen.dispose()
  expect(container.querySelector('.suggestion')).toBeNull()
})
