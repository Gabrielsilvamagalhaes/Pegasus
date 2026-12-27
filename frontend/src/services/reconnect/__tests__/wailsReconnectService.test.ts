import { describe, expect, it } from 'vitest'
import { createWailsReconnectService, type EndedEventSource } from '../wailsReconnectService'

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

describe('createWailsReconnectService', () => {
  it('remembers only the sessions whose server stopped answering', () => {
    const events = new FakeEndedEvents()
    const service = createWailsReconnectService(events)
    events.end('silent', true)
    events.end('dropped')
    expect(service.wasUnanswered('silent')).toBe(true)
    expect(service.wasUnanswered('dropped')).toBe(false)
  })
})
