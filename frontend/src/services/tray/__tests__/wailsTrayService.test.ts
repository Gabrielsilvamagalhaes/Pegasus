import { expect, test } from 'vitest'
import {
  createWailsTrayService,
  type TrayBindings,
  type TrayEventSource,
} from '../wailsTrayService'

class FakeTrayBindings implements TrayBindings {
  keepsRunning = true

  async TrayState() {
    return { isAvailable: true, keepsRunning: this.keepsRunning }
  }

  async SetKeepsRunning(keepsRunning: boolean) {
    this.keepsRunning = keepsRunning
  }
}

class FakeTrayEvents implements TrayEventSource {
  listener: (() => void) | null = null

  On(_: string, listener: () => void): () => void {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

test('reads and saves what closing the window does', async () => {
  const service = createWailsTrayService(new FakeTrayBindings(), new FakeTrayEvents())
  await service.setKeepsRunning(false)
  expect(await service.state()).toEqual({ isAvailable: true, keepsRunning: false })
})

test('tells that the waiting requests are wanted until unsubscribed', () => {
  const events = new FakeTrayEvents()
  let told = 0
  const stop = createWailsTrayService(new FakeTrayBindings(), events).onRequestsWanted(() => told++)
  events.listener?.()
  stop()
  expect([told, events.listener]).toEqual([1, null])
})
