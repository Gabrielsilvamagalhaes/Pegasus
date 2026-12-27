import { expect, test } from 'vitest'
import {
  type BackendControl,
  createWailsTakeoverService,
  type TakeoverBindings,
  type TakeoverEventSource,
} from '../wailsTakeoverService'

class FakeTakeoverBindings implements TakeoverBindings {
  controls: BackendControl[] | null = null
  readonly handedBack: string[] = []

  async ListControls(): Promise<BackendControl[] | null> {
    return this.controls
  }

  async HandBackControl(id: string): Promise<void> {
    this.handedBack.push(id)
  }
}

class FakeTakeoverEvents implements TakeoverEventSource {
  private readonly listeners = new Map<string, (event: { data: BackendControl }) => void>()

  On(name: string, listener: (event: { data: BackendControl }) => void): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }

  emit(data: BackendControl): void {
    this.listeners.get('session:control-changed')?.({ data })
  }
}

const sent = { sessionId: 's', controller: 'agent', agentGone: false }

test('lists who controls the terminals and hands one back', async () => {
  const bindings = new FakeTakeoverBindings()
  const service = createWailsTakeoverService(bindings, new FakeTakeoverEvents())
  expect(await service.listControls()).toEqual([])
  bindings.controls = [sent]
  expect(await service.listControls()).toEqual([sent])
  await service.handBack('s')
  expect(bindings.handedBack).toEqual(['s'])
})

test('reports changes until unsubscribed, and doubts are the control of the user', () => {
  const events = new FakeTakeoverEvents()
  const heard: string[] = []
  const service = createWailsTakeoverService(new FakeTakeoverBindings(), events)
  const stop = service.onChanged(({ controller }) => heard.push(controller))
  events.emit(sent)
  events.emit({ ...sent, controller: '' })
  stop()
  events.emit(sent)
  expect(heard).toEqual(['agent', 'user'])
})
