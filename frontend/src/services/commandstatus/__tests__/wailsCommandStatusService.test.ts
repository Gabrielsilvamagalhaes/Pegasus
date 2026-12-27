import { expect, test } from 'vitest'
import type { WaitingCommand } from '../../../types/commandstatus/waitingCommand'
import {
  type CommandStatusBindings,
  type CommandStatusEventSource,
  createWailsCommandStatusService,
} from '../wailsCommandStatusService'

class FakeCommandStatusBindings implements CommandStatusBindings {
  waiting: WaitingCommand[] | null = null

  async ListWaitingCommands(): Promise<WaitingCommand[] | null> {
    return this.waiting
  }
}

class FakeCommandStatusEvents implements CommandStatusEventSource {
  private readonly listeners = new Map<string, (event: { data: WaitingCommand }) => void>()

  On(name: string, listener: (event: { data: WaitingCommand }) => void): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }

  emit(data: WaitingCommand): void {
    this.listeners.get('session:command-waiting')?.({ data })
  }
}

const sent = { sessionId: 's', hostName: 'web-1', waiting: true }

test('lists the waiting commands', async () => {
  const bindings = new FakeCommandStatusBindings()
  const service = createWailsCommandStatusService(bindings, new FakeCommandStatusEvents())
  expect(await service.listWaiting()).toEqual([])
  bindings.waiting = [sent]
  expect(await service.listWaiting()).toEqual([{ sessionId: 's', waiting: true }])
})

test('reports changes until unsubscribed', () => {
  const events = new FakeCommandStatusEvents()
  const heard: WaitingCommand[] = []
  const service = createWailsCommandStatusService(new FakeCommandStatusBindings(), events)
  const stop = service.onChanged((changed) => heard.push(changed))
  events.emit(sent)
  stop()
  events.emit(sent)
  expect(heard).toEqual([{ sessionId: 's', waiting: true }])
})
