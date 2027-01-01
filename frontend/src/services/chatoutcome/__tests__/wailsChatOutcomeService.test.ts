import { expect, test } from 'vitest'
import {
  type ChatOutcomeBindings,
  type ChatOutcomeEventSource,
  createWailsChatOutcomeService,
} from '../wailsChatOutcomeService'
import { chatOutcome } from './FakeChatOutcomeService'

class FakeChatOutcomeBindings implements ChatOutcomeBindings {
  isEnabled = true

  async ChatNotices() {
    return this.isEnabled
  }

  async SetChatNotices(isEnabled: boolean) {
    this.isEnabled = isEnabled
  }
}

type Listener = (event: { data: never }) => void

class FakeChatOutcomeEvents implements ChatOutcomeEventSource {
  readonly listeners = new Map<string, Listener>()

  On(name: string, listener: Listener) {
    this.listeners.set(name, listener)
    return () => {
      this.listeners.delete(name)
    }
  }

  send(name: string, data: unknown) {
    this.listeners.get(name)?.({ data: data as never })
  }
}

test('reads and saves whether the desktop tells', async () => {
  const service = createWailsChatOutcomeService(
    new FakeChatOutcomeBindings(),
    new FakeChatOutcomeEvents(),
  )
  await service.saveNotices(false)
  expect(await service.readNotices()).toBe(false)
})

test('tells of outcomes and wanted chats until unsubscribed', () => {
  const events = new FakeChatOutcomeEvents()
  const service = createWailsChatOutcomeService(new FakeChatOutcomeBindings(), events)
  const told: unknown[] = []
  const stops = [
    service.onOutcome((outcome) => told.push(outcome)),
    service.onWanted((agent) => told.push(agent)),
  ]
  events.send('chat:outcome', { ...chatOutcome(), kind: 'of a later version' })
  events.send(
    'chat:outcome',
    chatOutcome({ kind: 'failed', failure: { kind: 'offline', detail: '' } }),
  )
  events.send('chat:wanted', { agent: 2 })
  expect(told).toEqual([
    chatOutcome(),
    chatOutcome({ kind: 'failed', failure: { kind: 'offline', detail: '' } }),
    2,
  ])
  for (const stop of stops) stop()
  expect(events.listeners.size).toBe(0)
})
