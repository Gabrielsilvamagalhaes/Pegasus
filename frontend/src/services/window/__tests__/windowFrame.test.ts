import { expect, test } from 'vitest'
import { createWailsWindowFrame, type WindowEventSource, type WindowRuntime } from '../windowFrame'

class FakeWindowRuntime implements WindowRuntime {
  calls: string[] = []

  async Minimise(): Promise<void> {
    this.calls.push('Minimise')
  }

  async ToggleMaximise(): Promise<void> {
    this.calls.push('ToggleMaximise')
  }

  async Close(): Promise<void> {
    this.calls.push('Close')
  }

  async IsMaximised(): Promise<boolean> {
    return true
  }
}

class FakeWindowEvents implements WindowEventSource {
  readonly listeners = new Map<string, (event: unknown) => void>()

  On(name: string, listener: (event: unknown) => void): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }
}

test('passes on what is asked of the window', async () => {
  const runtime = new FakeWindowRuntime()
  const frame = createWailsWindowFrame(runtime, new FakeWindowEvents())
  await frame.minimise()
  await frame.toggleMaximise()
  await frame.close()
  expect(runtime.calls).toEqual(['Minimise', 'ToggleMaximise', 'Close'])
  expect(await frame.isMaximised()).toBe(true)
})

test('tells when the window is maximised and when it is not anymore', () => {
  const events = new FakeWindowEvents()
  const told: boolean[] = []
  const frame = createWailsWindowFrame(new FakeWindowRuntime(), events)
  const stop = frame.onMaximisedChange((isMaximised) => told.push(isMaximised))
  events.listeners.get('common:WindowMaximise')?.({})
  events.listeners.get('common:WindowUnMaximise')?.({})
  expect(told).toEqual([true, false])
  stop()
  expect(events.listeners.size).toBe(0)
})
