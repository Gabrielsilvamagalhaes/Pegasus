import { expect, test } from 'vitest'
import {
  createWailsPanicService,
  type PanicBindings,
  type PanicEventSource,
} from '../wailsPanicService'

class FakePanicBindings implements PanicBindings {
  calls: string[] = []

  async PanicStatus() {
    this.calls.push('PanicStatus')
    return { blocked: true, saved: true }
  }

  async BlockAgent() {
    this.calls.push('BlockAgent')
  }

  async UnblockAgent() {
    this.calls.push('UnblockAgent')
  }

  async InterruptAgentSessions() {
    this.calls.push('InterruptAgentSessions')
    return 3
  }
}

class FakePanicEvents implements PanicEventSource {
  listeners: Partial<Record<string, () => void>> = {}

  On(name: string, listener: () => void): () => void {
    this.listeners[name] = listener
    return () => delete this.listeners[name]
  }
}

test('tells of changes and of a wish to allow the agent until unsubscribed', () => {
  const events = new FakePanicEvents()
  const service = createWailsPanicService(new FakePanicBindings(), events)
  const told: string[] = []
  const stops = [
    service.onChanged(() => told.push('changed')),
    service.onAllowWanted(() => told.push('allow')),
  ]
  events.listeners['panic:changed']?.()
  events.listeners['tray:allow-wanted']?.()
  expect(told).toEqual(['changed', 'allow'])
  for (const stop of stops) stop()
  expect(events.listeners).toEqual({})
})

test('passes every call to the backend', async () => {
  const bindings = new FakePanicBindings()
  const service = createWailsPanicService(bindings, new FakePanicEvents())
  expect(await service.status()).toEqual({ blocked: true, saved: true })
  await service.block()
  await service.unblock()
  expect(await service.interruptAgentSessions()).toBe(3)
  expect(bindings.calls).toEqual([
    'PanicStatus',
    'BlockAgent',
    'UnblockAgent',
    'InterruptAgentSessions',
  ])
})
