import { expect, test } from 'vitest'
import {
  createWailsWindowCloseService,
  type SentWindowLosses,
  type WindowLosses,
} from '../windowCloseService'

class FakeWindowCloseBindings {
  calls = 0
  unsaved = 0
  unapplied = 0

  async ConfirmClose(): Promise<void> {
    this.calls++
  }

  async NoteUnsavedFiles(count: number): Promise<void> {
    this.unsaved = count
  }

  async NoteUnappliedChanges(count: number): Promise<void> {
    this.unapplied = count
  }
}

class FakeCloseEventSource {
  private listener: (event: { data: SentWindowLosses }) => void = () => {}

  On(_: string, listener: (event: { data: SentWindowLosses }) => void): () => void {
    this.listener = listener
    return () => {
      this.listener = () => {}
    }
  }

  emit(losses: SentWindowLosses): void {
    this.listener({ data: losses })
  }
}

test('reports close requests until unsubscribed and confirms them', async () => {
  const bindings = new FakeWindowCloseBindings()
  const events = new FakeCloseEventSource()
  const service = createWailsWindowCloseService(bindings, events)
  const asked: WindowLosses[] = []
  const stop = service.onCloseRequested((losses) => asked.push(losses))
  const losses = { activeSessions: 2, unsavedFiles: 1, unappliedChanges: 5, isSeveral: true }
  events.emit({ ...losses, workingAgents: null })
  stop()
  events.emit({ ...losses, activeSessions: 3, workingAgents: [2] })
  await service.confirmClose()
  expect(asked).toEqual([{ ...losses, workingAgents: [] }])
  expect(bindings.calls).toBe(1)
  await service.noteUnsavedFiles(4)
  await service.noteUnappliedChanges(6)
  expect([bindings.unsaved, bindings.unapplied]).toEqual([4, 6])
})
