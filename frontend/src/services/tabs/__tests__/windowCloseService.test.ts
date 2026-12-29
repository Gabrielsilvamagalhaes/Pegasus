import { expect, test } from 'vitest'
import { createWailsWindowCloseService } from '../windowCloseService'

class FakeWindowCloseBindings {
  calls = 0
  unsaved = 0

  async ConfirmClose(): Promise<void> {
    this.calls++
  }

  async NoteUnsavedFiles(count: number): Promise<void> {
    this.unsaved = count
  }
}

class FakeCloseEventSource {
  private listener: (event: { data: { activeSessions: number; unsavedFiles: number } }) => void =
    () => {}

  On(
    _: string,
    listener: (event: { data: { activeSessions: number; unsavedFiles: number } }) => void,
  ): () => void {
    this.listener = listener
    return () => {
      this.listener = () => {}
    }
  }

  emit(activeSessions: number, unsavedFiles: number): void {
    this.listener({ data: { activeSessions, unsavedFiles } })
  }
}

test('reports close requests until unsubscribed and confirms them', async () => {
  const bindings = new FakeWindowCloseBindings()
  const events = new FakeCloseEventSource()
  const service = createWailsWindowCloseService(bindings, events)
  const asked: number[][] = []
  const stop = service.onCloseRequested((...counts) => asked.push(counts))
  events.emit(2, 1)
  stop()
  events.emit(3, 0)
  await service.confirmClose()
  expect(asked).toEqual([[2, 1]])
  expect(bindings.calls).toBe(1)
  await service.noteUnsavedFiles(4)
  expect(bindings.unsaved).toBe(4)
})
