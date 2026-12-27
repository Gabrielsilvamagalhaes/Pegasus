import { expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import type { PasswordLogin } from '../../../types/terminal/terminal'
import { useTerminalConnection } from '../useTerminalConnection'

const login: PasswordLogin = {
  address: 'host',
  port: 22,
  user: 'root',
  password: 's3cret',
  size: { columns: 80, rows: 24 },
}

test('keeps the target of an open session and not its password', async () => {
  const connection = useTerminalConnection(new FakeTerminalService())
  const pending = connection.connect(login)
  expect(connection.connecting.value).toBe(true)
  await pending
  expect(connection.connecting.value).toBe(false)
  expect(connection.session.value).toEqual({
    id: 'fake-session',
    target: { address: 'host', port: 22, user: 'root' },
    endReason: null,
  })
})

test('exposes why connecting failed and clears it on the next try', async () => {
  const service = new FakeTerminalService()
  const connection = useTerminalConnection(service)
  service.openError = new Error('x', { cause: { code: 'auth_rejected', detail: 'refused' } })
  await connection.connect(login)
  expect(connection.failure.value).toEqual({ code: 'auth_rejected', detail: 'refused' })
  expect(connection.session.value).toBeNull()

  service.openError = null
  await connection.connect(login)
  expect(connection.failure.value).toBeNull()
})

test('keeps an ended session until starting over', async () => {
  const service = new FakeTerminalService()
  const connection = useTerminalConnection(service)
  await connection.connect(login)
  service.end('connection_lost')
  expect(connection.session.value?.endReason).toBe('connection_lost')
  connection.startOver()
  expect(connection.session.value).toBeNull()
})

test('closes the session on disconnect', async () => {
  const service = new FakeTerminalService()
  const connection = useTerminalConnection(service)
  await connection.connect(login)
  await connection.disconnect()
  expect(service.closed).toEqual(['fake-session'])
  expect(connection.session.value?.endReason).toBe('closed')
})
