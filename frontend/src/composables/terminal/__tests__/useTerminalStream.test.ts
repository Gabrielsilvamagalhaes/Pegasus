import { expect, test } from 'vitest'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { outputWindowBytes, useTerminalStream } from '../useTerminalStream'

function attachFixture() {
  const service = new FakeTerminalService()
  const screen = new FakeTerminalScreen()
  const stream = useTerminalStream(service, () => screen)
  const detach = stream.attach(document.createElement('div'), service.sessionId)
  return { service, screen, detach }
}

test('grants a window up front and then what the screen consumed', async () => {
  const { service, screen } = attachFixture()
  await Promise.resolve()
  await Promise.resolve()
  service.print('hello')
  expect(screen.drawn).toBe('hello')
  expect(service.credits).toEqual([outputWindowBytes, 5])
})

test('sends typed text and new sizes to the session', () => {
  const { service, screen } = attachFixture()
  screen.type('ls\r')
  screen.resizeTo({ columns: 120, rows: 40 })
  expect(service.typed).toEqual(['ls\r'])
  expect(service.sizes).toEqual([{ columns: 120, rows: 40 }])
  expect(screen.focused).toBe(true)
})

test('stops drawing after detach', () => {
  const { service, screen, detach } = attachFixture()
  detach()
  service.print('late')
  expect(screen.drawn).toBe('')
  expect(screen.disposed).toBe(true)
})
