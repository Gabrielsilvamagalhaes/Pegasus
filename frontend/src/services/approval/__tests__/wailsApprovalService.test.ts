import { expect, test } from 'vitest'
import {
  type ApprovalBindings,
  type ApprovalEventPayloads,
  type ApprovalEventSource,
  type BackendApproval,
  createWailsApprovalService,
} from '../wailsApprovalService'

class FakeApprovalBindings implements ApprovalBindings {
  waiting: BackendApproval[] | null = null
  readonly answers: [string, boolean][] = []

  async ListApprovals(): Promise<BackendApproval[] | null> {
    return this.waiting
  }

  async AnswerApproval(id: string, isApproved: boolean): Promise<void> {
    this.answers.push([id, isApproved])
  }
}

type Listener = (event: { data: ApprovalEventPayloads[keyof ApprovalEventPayloads] }) => void

class FakeApprovalEvents implements ApprovalEventSource {
  private readonly listeners = new Map<string, Listener>()

  On(name: string, listener: Listener | ((event: never) => void)): () => void {
    this.listeners.set(name, listener as Listener)
    return () => this.listeners.delete(name)
  }

  emit<Name extends keyof ApprovalEventPayloads>(name: Name, data: ApprovalEventPayloads[Name]) {
    this.listeners.get(name)?.({ data })
  }
}

const sent = { id: 'r', kind: 'command', sessionId: 's', parts: [{ text: 'ls', escaped: false }] }

test('lists and answers requests', async () => {
  const bindings = new FakeApprovalBindings()
  const service = createWailsApprovalService(bindings, new FakeApprovalEvents())
  expect(await service.listRequests()).toEqual([])
  bindings.waiting = [sent, { ...sent, id: 'empty', parts: null }]
  expect(await service.listRequests()).toEqual([sent, { ...sent, id: 'empty', parts: [] }])
  await service.answer('r', true)
  await service.answer('r', false)
  expect(bindings.answers).toEqual([
    ['r', true],
    ['r', false],
  ])
})

test('reports requests and their end until unsubscribed', () => {
  const events = new FakeApprovalEvents()
  const service = createWailsApprovalService(new FakeApprovalBindings(), events)
  const heard: unknown[] = []
  const stops = [
    service.onAsked((request) => heard.push(request)),
    service.onSettled((id) => heard.push(id)),
  ]
  events.emit('approval:asked', sent)
  events.emit('approval:settled', { id: 'r' })
  for (const stop of stops) stop()
  events.emit('approval:asked', sent)
  events.emit('approval:settled', { id: 'r' })
  expect(heard).toEqual([sent, 'r'])
})
