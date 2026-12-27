import { expect, test } from 'vitest'
import { createWailsWindowCloseService } from '../windowCloseService'

class FakeWindowCloseBindings {
  calls = 0

  async ConfirmClose(): Promise<void> {
    this.calls++
  }
}

class FakeCloseEventSource {
  private listener: (event: { data: { activeSessions: number } }) => void = () => {}

  On(_: string, listener: (event: { data: { activeSessions: number } }) => void): () => void {
    this.listener = listener
    return () => {
      this.listener = () => {}
    }
  }

  emit(activeSessions: number): void {
    this.listener({ data: { activeSessions } })
  }
}

test('reports close requests until unsubscribed and confirms them', async () => {
  const bindings = new FakeWindowCloseBindings()
  const events = new FakeCloseEventSource()
  const service = createWailsWindowCloseService(bindings, events)
  const asked: number[] = []
  const stop = service.onCloseRequested((count) => asked.push(count))
  events.emit(2)
  stop()
  events.emit(3)
  await service.confirmClose()
  expect(asked).toEqual([2])
  expect(bindings.calls).toBe(1)
})
