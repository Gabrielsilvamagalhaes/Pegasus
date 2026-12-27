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

const sent = { sessionId: 's', controller: 'agent', agentGone: false, blocked: '' }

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

test.each([
  ['', ''],
  ['command_running', 'command_running'],
  ['other_prompt', 'other_prompt'],
  ['line_waiting', 'line_waiting'],
  ['prompt_outdated', 'prompt_outdated'],
  ['prompt_unknown', 'prompt_unknown'],
  ['something new', 'prompt_unknown'],
])('takes the block %j for %j', async (blocked, want) => {
  const bindings = new FakeTakeoverBindings()
  bindings.controls = [{ ...sent, blocked }]
  const [control] = await createWailsTakeoverService(
    bindings,
    new FakeTakeoverEvents(),
  ).listControls()
  expect(control?.blocked).toBe(want)
})
