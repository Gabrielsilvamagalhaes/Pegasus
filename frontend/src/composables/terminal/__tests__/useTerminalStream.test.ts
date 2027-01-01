import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { fakeBlockTexts } from '../../../services/terminal/blocks/__tests__/FakeBlockSurroundings'
import type { BlockSurroundings } from '../../../services/terminal/blocks/drawCommandBlocks'
import type { CommandMark } from '../../../types/terminal/commandMark'
import type { TerminalSize } from '../../../types/terminal/terminal'
import { type FontShortcut, outputWindowBytes, useTerminalStream } from '../useTerminalStream'

function attachFixture(copiesSelection = false) {
  const service = new FakeTerminalService()
  const screen = new FakeTerminalScreen()
  const clipboard = new FakeTerminalClipboard()
  const fontShortcuts: FontShortcut[] = []
  const onFontShortcut = (shortcut: FontShortcut) => fontShortcuts.push(shortcut)
  const directories: string[] = []
  const sizes: TerminalSize[] = []
  const surroundings: BlockSurroundings[] = []
  const openScreen = (_: HTMLElement, blocks: BlockSurroundings) => {
    surroundings.push(blocks)
    return screen
  }
  const stream = useTerminalStream(service, openScreen, {
    clipboard,
    blockTexts: fakeBlockTexts,
    onFontShortcut,
    shortcutOf: () => null,
    copiesSelection: () => copiesSelection,
    onDirectory: (id, directory) => directories.push(`${id} ${directory}`),
    onSize: (size) => sizes.push(size),
  })
  const attached = stream.attach(document.createElement('div'), service.sessionId)
  return { service, screen, clipboard, fontShortcuts, directories, sizes, surroundings, attached }
}

test('grants a window up front and then what the screen consumed', async () => {
  const { service, screen } = attachFixture()
  await flushPromises()
  service.print('hello')
  expect(screen.drawn).toBe('hello')
  expect(service.credits).toEqual([outputWindowBytes, 5])
})

test('hands marks to the screen and tells the directory of each prompt', async () => {
  const { service, screen, directories } = attachFixture()
  await flushPromises()
  const started: CommandMark = { offset: 0, kind: 'line_started' }
  const prompt: CommandMark = { offset: 0, kind: 'prompt', exitCode: 0, directory: '/srv' }
  service.print('', service.sessionId, [started, prompt])
  await flushPromises()
  expect(screen.marks).toEqual([started, prompt])
  expect(directories).toEqual([`${service.sessionId} /srv`])
  // An empty chunk used no credit.
  expect(service.credits).toEqual([outputWindowBytes])
})

test('copies the output of a block, and never an empty one', async () => {
  const { clipboard, surroundings } = attachFixture()
  expect(await surroundings[0]?.onCopyOutput('active')).toBe(true)
  expect(await surroundings[0]?.onCopyOutput('')).toBe(false)
  expect(clipboard.text).toBe('active')
})

test('tells when the clipboard did not take the output', async () => {
  const { clipboard, surroundings } = attachFixture()
  clipboard.error = new Error('no clipboard')
  expect(await surroundings[0]?.onCopyOutput('active')).toBe(false)
})

test('sends typed text and new sizes to the session', () => {
  const { service, screen, sizes, attached } = attachFixture()
  screen.type('ls\r')
  screen.resizeTo({ columns: 120, rows: 40 })
  attached.focus()
  attached.setFontSize(18)
  expect(service.typed).toEqual(['ls\r'])
  expect(service.sizes).toEqual([{ columns: 120, rows: 40 }])
  expect(sizes).toEqual(service.sizes)
  expect([screen.focused, screen.fontSize]).toEqual([true, 18])
})

test('copies the selection and pastes the clipboard into the session', async () => {
  const { service, screen, clipboard } = attachFixture()
  clipboard.text = 'kept'
  screen.press('copy')
  expect(clipboard.text).toBe('kept')
  screen.selected = 'uptime'
  screen.press('copy')
  screen.press('paste')
  await flushPromises()
  expect(clipboard.text).toBe('uptime')
  expect(service.typed).toEqual(['uptime'])
})

test('copies a selection without a shortcut only for who wants that', async () => {
  const usual = attachFixture()
  usual.screen.select('uptime')
  await flushPromises()
  expect(usual.clipboard.text).toBe('')
  const { screen, clipboard } = attachFixture(true)
  screen.select('uptime')
  await flushPromises()
  expect(clipboard.text).toBe('uptime')
})

test('gives the cursor its shape', () => {
  const { screen, attached } = attachFixture()
  attached.setCursor({ cursorShape: 'line', isCursorBlinking: true, copiesSelection: false })
  expect(screen.cursor).toBe('line, blinking')
})

test('passes font shortcuts on', () => {
  const { screen, fontShortcuts } = attachFixture()
  screen.press('fontLarger')
  expect(fontShortcuts).toEqual(['fontLarger'])
})

test('stops drawing after detach', () => {
  const { service, screen, attached } = attachFixture()
  attached.detach()
  service.print('late')
  expect(screen.drawn).toBe('')
  expect(screen.disposed).toBe(true)
})

test('goes on with another session, which gets nothing that was meant for the lost one', async () => {
  const { service, screen, attached } = attachFixture()
  await flushPromises()
  service.print('before')
  screen.resizeTo({ columns: 100, rows: 30 })
  await flushPromises()
  const resuming = attached.resume('next', () => ['back'])
  screen.type('lost')
  service.print('late')
  await resuming
  service.print('after', 'next')
  screen.type('ls')
  await flushPromises()
  expect(screen.drawn).toBe('before\n[back]\nafter')
  expect(service.typed).toEqual(['ls'])
  // The new session may have opened with the size of another moment.
  expect(service.sizes.at(-1)).toEqual({ columns: 100, rows: 30 })
  expect(service.credits.filter((bytes) => bytes === outputWindowBytes)).toHaveLength(2)
})

test('takes up no session when the terminal went away meanwhile', async () => {
  const { service, screen, attached } = attachFixture()
  const resuming = attached.resume('next', () => [])
  attached.detach()
  await resuming
  service.print('after', 'next')
  expect(screen.drawn).not.toContain('after')
})
