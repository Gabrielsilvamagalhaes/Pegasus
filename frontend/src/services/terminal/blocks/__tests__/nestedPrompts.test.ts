import { Terminal } from '@xterm/xterm'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { outputText } from '../blockOutput'
import { NestedPrompts, quietTime } from '../nestedPrompts'
import { TrackedBlocks } from '../trackedBlocks'
import { writeText } from './writeText'

let terminal: Terminal
let blocks: TrackedBlocks
let nestedPrompts: NestedPrompts

/** A session in which the user entered `sudo -i`. */
beforeEach(async () => {
  terminal = new Terminal({ cols: 20, rows: 6, scrollback: 50, allowProposedApi: true })
  blocks = new TrackedBlocks(terminal, () => {})
  nestedPrompts = new NestedPrompts(terminal, blocks)
  blocks.note({ offset: 0, kind: 'prompt', exitCode: 0, directory: '' })
  await writeText(terminal, 'me@web:~$ sudo -i\r\n')
  blocks.note({ offset: 0, kind: 'line_started' })
})

afterEach(() => {
  nestedPrompts.dispose()
  terminal.dispose()
})

/** Presses Enter behind `command`, once the shell echoed that, and prints `output`. */
async function run(command: string, output: string): Promise<void> {
  terminal.input(command)
  await writeText(terminal, command)
  terminal.input('\r')
  await writeText(terminal, `\r\n${output}`)
}

async function becomeQuiet(): Promise<void> {
  await vi.waitFor(() => expect(blocks.current.at(-1)?.starter).toBeNull(), quietTime * 5)
}

const copied = () => blocks.current.map((block) => outputText(terminal.buffer.normal, block))

test('gives each command its own output, also when nobody types after the last', async () => {
  await writeText(terminal, 'root@web:~# ')
  await run('id', '0\r\nroot@web:~# ')
  await run('cd /srv', 'root@web:/srv# ')
  await run('ls', 'a\r\nb\r\nroot@web:/srv# ')
  await becomeQuiet()
  expect(copied()).toEqual(['', '0', '', 'a\nb', ''])
})

test('leaves out a command that takes several rows, and keeps a last line without an end', async () => {
  await writeText(terminal, 'root@web:~# ')
  await run('echo one two three four', 'one two three four\r\nroot@web:~# ')
  await run('printf x', 'xroot@web:~# ')
  await becomeQuiet()
  expect(copied()).toEqual(['', 'one two three four', 'x', ''])
})

test('leaves a question of the program and a full screen program alone', async () => {
  await run('', '[sudo] password: ')
  await run('', '\x1b[?1049h# ')
  await new Promise((resolve) => setTimeout(resolve, quietTime * 1.5))
  expect(blocks.current).toHaveLength(1)
})

test('hears nothing once it is disposed', async () => {
  nestedPrompts.dispose()
  await writeText(terminal, 'root@web:~# ')
  terminal.input('x')
  expect(blocks.current).toHaveLength(1)
})
