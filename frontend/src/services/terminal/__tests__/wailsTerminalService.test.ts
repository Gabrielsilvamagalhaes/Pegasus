import { expect, test } from 'vitest'
import type { CommandMark } from '../../../types/terminal/commandMark'
import type { PasswordLogin, TerminalSize } from '../../../types/terminal/terminal'
import {
  type BackendSession,
  createWailsTerminalService,
  type TerminalBindings,
  type TerminalEventPayloads,
  type TerminalEventSource,
} from '../wailsTerminalService'

const backendSession: BackendSession = {
  sessionId: 'one',
  hostId: '',
  label: '',
  address: '10.0.0.1',
  port: 22,
  user: 'root',
  opener: 'agent',
  program: { kind: '', name: '' },
}

class FakeTerminalBindings implements TerminalBindings {
  readonly calls: unknown[][] = []

  async OpenWithPassword(login: PasswordLogin): Promise<string> {
    this.calls.push(['open', login.address])
    return 'backend-id'
  }

  async Write(id: string, typed: string): Promise<void> {
    this.calls.push(['write', id, typed])
  }

  async Resize(id: string, size: TerminalSize): Promise<void> {
    this.calls.push(['resize', id, size])
  }

  async GrantOutputCredit(id: string, bytes: number): Promise<void> {
    this.calls.push(['credit', id, bytes])
  }

  async Close(id: string): Promise<void> {
    this.calls.push(['close', id])
  }

  async ListSessions(): Promise<BackendSession[]> {
    return [backendSession]
  }
}

type EventName = keyof TerminalEventPayloads

class FakeTerminalEventSource implements TerminalEventSource {
  private listeners = new Map<EventName, Set<(event: { data: never }) => void>>()

  On<Name extends EventName>(
    name: Name,
    listener: (event: { data: TerminalEventPayloads[Name] }) => void,
  ): () => void {
    const registered = this.listeners.get(name) ?? new Set()
    this.listeners.set(name, registered.add(listener))
    return () => registered.delete(listener)
  }

  emit<Name extends EventName>(name: Name, data: TerminalEventPayloads[Name]): void {
    for (const listener of this.listeners.get(name) ?? []) listener({ data: data as never })
  }
}

function createFixture() {
  const bindings = new FakeTerminalBindings()
  const events = new FakeTerminalEventSource()
  return { bindings, events, service: createWailsTerminalService(bindings, events) }
}

test('encodes typed bytes and forwards the other calls as they are', async () => {
  const { bindings, service } = createFixture()
  await service.write('one', new TextEncoder().encode('ls\r'))
  await service.resize('one', { columns: 90, rows: 20 })
  await service.grantOutputCredit('one', 512)
  await service.close('one')
  expect(bindings.calls).toEqual([
    ['write', 'one', 'bHMN'],
    ['resize', 'one', { columns: 90, rows: 20 }],
    ['credit', 'one', 512],
    ['close', 'one'],
  ])
})

test('delivers decoded output of the subscribed session only, until unsubscribed', () => {
  const { events, service } = createFixture()
  const received: Uint8Array[] = []
  const unsubscribe = service.onOutput('one', (chunk) => received.push(chunk))
  events.emit('terminal:output', { sessionId: 'two', chunk: 'bm8=' })
  events.emit('terminal:output', { sessionId: 'one', chunk: 'aGk=' })
  unsubscribe()
  events.emit('terminal:output', { sessionId: 'one', chunk: 'bGF0ZQ==' })
  expect(received).toEqual([new TextEncoder().encode('hi')])
})

test('delivers the marks of a chunk, without the ones it does not know', () => {
  const { events, service } = createFixture()
  const received: (readonly CommandMark[])[] = []
  service.onOutput('one', (_, marks) => received.push(marks))
  const plain = { offset: 2, exitCode: 0, hasExitCode: false, directory: '' }
  events.emit('terminal:output', {
    sessionId: 'one',
    chunk: 'aGk=',
    marks: [
      { ...plain, kind: 'prompt', exitCode: 3, hasExitCode: true, directory: '/srv' },
      { ...plain, kind: 'prompt', mayHaveInput: true },
      { ...plain, kind: 'line_started' },
      { ...plain, kind: 'command_started' },
      { ...plain, kind: 'command_ended', exitCode: 1, hasExitCode: true },
      { ...plain, kind: 'brand_new' },
    ],
  })
  events.emit('terminal:output', { sessionId: 'one', chunk: 'aGk=', marks: null })
  const marks: CommandMark[] = [
    { offset: 2, kind: 'prompt', exitCode: 3, directory: '/srv', mayHaveInput: false },
    { offset: 2, kind: 'prompt', exitCode: null, directory: '', mayHaveInput: true },
    { offset: 2, kind: 'line_started' },
    { offset: 2, kind: 'command_started' },
    { offset: 2, kind: 'command_ended', exitCode: 1 },
  ]
  expect(received).toEqual([marks, []])
})

test('delivers the end of the subscribed session only', () => {
  const { events, service } = createFixture()
  const reasons: string[] = []
  service.onEnded('one', (reason) => reasons.push(reason))
  events.emit('terminal:ended', { sessionId: 'two', reason: 'closed' })
  events.emit('terminal:ended', { sessionId: 'one', reason: 'exited' })
  expect(reasons).toEqual(['exited'])
})

test('lists sessions and reports the ones opened', async () => {
  const { events, service } = createFixture()
  const opened: string[] = []
  service.onOpened((session) => opened.push(`${session.sessionId} ${session.opener}`))
  events.emit('session:opened', backendSession)
  expect(opened).toEqual(['one agent'])
  const { program, ...own } = backendSession
  expect(await service.listSessions()).toEqual([own])
  expect(program.kind).toBe('')
})

test.each(['docker-shell', 'service-logs'])(
  'tells that a session runs %s in place of a login shell',
  async (kind) => {
    const { events, service } = createFixture()
    const program = { kind, name: 'redis' }
    const opened: unknown[] = []
    service.onOpened((session) => opened.push(session.program))
    events.emit('session:opened', { ...backendSession, program })
    expect(opened).toEqual([program])
  },
)
