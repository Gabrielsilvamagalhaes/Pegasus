import { expect, test } from 'vitest'
import { type AgentTabEventSource, createWailsAgentTabService } from '../agentTabService'

class FakeAgentTabEventSource implements AgentTabEventSource {
  private readonly listeners = new Map<string, (event: { data: { sessionId: string } }) => void>()

  On(name: string, listener: (event: { data: { sessionId: string } }) => void): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }

  emit(name: string, sessionId: string): void {
    this.listeners.get(name)?.({ data: { sessionId } })
  }
}

test('reports the sessions agents close until unsubscribed', () => {
  const events = new FakeAgentTabEventSource()
  const closed: string[] = []
  const stop = createWailsAgentTabService(events).onClosedByAgent((id) => closed.push(id))
  events.emit('session:closed-by-agent', 'a')
  stop()
  events.emit('session:closed-by-agent', 'b')
  expect(closed).toEqual(['a'])
})
