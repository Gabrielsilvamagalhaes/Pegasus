import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { type FontShortcut, outputWindowBytes, useTerminalStream } from '../useTerminalStream'

function attachFixture() {
  const service = new FakeTerminalService()
  const screen = new FakeTerminalScreen()
  const clipboard = new FakeTerminalClipboard()
  const fontShortcuts: FontShortcut[] = []
  const onFontShortcut = (shortcut: FontShortcut) => fontShortcuts.push(shortcut)
  const stream = useTerminalStream(service, () => screen, { clipboard, onFontShortcut })
  const attached = stream.attach(document.createElement('div'), service.sessionId)
  return { service, screen, clipboard, fontShortcuts, attached }
}

test('grants a window up front and then what the screen consumed', async () => {
  const { service, screen } = attachFixture()
  await flushPromises()
  service.print('hello')
  expect(screen.drawn).toBe('hello')
  expect(service.credits).toEqual([outputWindowBytes, 5])
})

test('sends typed text and new sizes to the session', () => {
  const { service, screen, attached } = attachFixture()
  screen.type('ls\r')
  screen.resizeTo({ columns: 120, rows: 40 })
  attached.focus()
  attached.setFontSize(18)
  expect(service.typed).toEqual(['ls\r'])
  expect(service.sizes).toEqual([{ columns: 120, rows: 40 }])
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
