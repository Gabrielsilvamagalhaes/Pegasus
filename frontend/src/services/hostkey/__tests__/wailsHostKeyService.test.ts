import { expect, test } from 'vitest'
import type { HostKeyIdentity, HostKeyQuestion } from '../../../types/hostkey/hostKey'
import {
  createWailsHostKeyService,
  type HostKeyBindings,
  type HostKeyEventPayloads,
  type HostKeyEventSource,
} from '../wailsHostKeyService'
import { webKeyQuestion } from './FakeHostKeyService'

class FakeHostKeyBindings implements HostKeyBindings {
  readonly calls: unknown[][] = []

  async PendingHostKeyQuestion(): Promise<HostKeyQuestion | null> {
    return webKeyQuestion()
  }

  async AnswerHostKeyQuestion(id: string, trusted: boolean): Promise<void> {
    this.calls.push(['answer', id, trusted])
  }

  async FindStoredHostKey(address: string, port: number): Promise<HostKeyIdentity | null> {
    this.calls.push(['find', address, port])
    return null
  }

  async ForgetHostKey(address: string, port: number): Promise<void> {
    this.calls.push(['forget', address, port])
  }
}

class FakeHostKeyEventSource implements HostKeyEventSource {
  private listeners = new Map<string, (event: { data: never }) => void>()

  On<Name extends keyof HostKeyEventPayloads>(
    name: Name,
    listener: (event: { data: HostKeyEventPayloads[Name] }) => void,
  ): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }

  emit<Name extends keyof HostKeyEventPayloads>(name: Name, data: HostKeyEventPayloads[Name]) {
    this.listeners.get(name)?.({ data: data as never })
  }
}

test('forwards the calls with the endpoint spread out', async () => {
  const bindings = new FakeHostKeyBindings()
  const service = createWailsHostKeyService(bindings, new FakeHostKeyEventSource())
  const endpoint = { address: 'web.example', port: 2222 }
  expect(await service.pendingQuestion()).toEqual(webKeyQuestion())
  await service.answer('q1', true)
  expect(await service.findStored(endpoint)).toBeNull()
  await service.forget(endpoint)
  expect(bindings.calls).toEqual([
    ['answer', 'q1', true],
    ['find', 'web.example', 2222],
    ['forget', 'web.example', 2222],
  ])
})

test('delivers questions and their end until unsubscribed', () => {
  const events = new FakeHostKeyEventSource()
  const service = createWailsHostKeyService(new FakeHostKeyBindings(), events)
  const heard: string[] = []
  const stopAsked = service.onAsked((question) => heard.push(`asked ${question.id}`))
  const stopSettled = service.onSettled((id) => heard.push(`settled ${id}`))
  events.emit('hostkey:asked', webKeyQuestion())
  events.emit('hostkey:settled', { id: 'q1' })
  stopAsked()
  stopSettled()
  events.emit('hostkey:asked', webKeyQuestion('q2'))
  events.emit('hostkey:settled', { id: 'q2' })
  expect(heard).toEqual(['asked q1', 'settled q1'])
})
