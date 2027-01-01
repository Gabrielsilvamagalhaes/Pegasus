import { describe, expect, it } from 'vitest'
import {
  createWailsReconnectService,
  type EndedEventSource,
  type ReconnectBindings,
} from '../wailsReconnectService'

type Listener = Parameters<EndedEventSource['On']>[1]

class FakeEndedEvents implements EndedEventSource {
  private listeners: Listener[] = []

  On(_: 'terminal:ended', listener: Listener): () => void {
    this.listeners.push(listener)
    return () => {}
  }

  end(sessionId: string, unanswered?: boolean): void {
    for (const listener of this.listeners) listener({ data: { sessionId, unanswered } })
  }
}

class FakeReconnectBindings implements ReconnectBindings {
  readonly calls: unknown[][] = []

  async ReconnectHost(...args: unknown[]): Promise<string> {
    this.calls.push(['host', ...args])
    return 'new'
  }

  async AskAndReconnectHost(...args: unknown[]): Promise<string> {
    this.calls.push(['ask', ...args])
    return 'new'
  }

  async ReconnectTyped(...args: unknown[]): Promise<string> {
    this.calls.push(['typed', ...args])
    return 'new'
  }

  async CheckServer(...args: unknown[]): Promise<void> {
    this.calls.push(['check', ...args])
  }
}

describe('createWailsReconnectService', () => {
  it('remembers only the sessions whose server stopped answering', () => {
    const events = new FakeEndedEvents()
    const service = createWailsReconnectService(new FakeReconnectBindings(), events)
    events.end('silent', true)
    events.end('dropped')
    expect(service.wasUnanswered('silent')).toBe(true)
    expect(service.wasUnanswered('dropped')).toBe(false)
  })

  it('hands each call to the backend', async () => {
    const bindings = new FakeReconnectBindings()
    const service = createWailsReconnectService(bindings, new FakeEndedEvents())
    const size = { columns: 80, rows: 24 }
    const lost = { sessionId: 'old', size, directory: '/srv' }
    const login = { address: 'web', port: 22, user: 'deploy', password: 'typed', size }
    expect(await service.reconnectHost('a', lost)).toBe('new')
    await service.reconnectHost('a', lost, 'typed')
    await service.askAndReconnectHost('a', lost)
    await service.reconnectTyped(login, lost)
    await service.checkServer({ address: 'web', port: 22 })
    expect(bindings.calls).toEqual([
      ['host', 'a', lost, ''],
      ['host', 'a', lost, 'typed'],
      ['ask', 'a', lost],
      ['typed', login, lost],
      ['check', 'web', 22],
    ])
  })
})
