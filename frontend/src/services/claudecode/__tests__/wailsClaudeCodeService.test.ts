import { expect, test } from 'vitest'
import {
  type ClaudeCodeBindings,
  createWailsClaudeCodeService,
  type IntervalTimers,
  type SentRegistration,
} from '../wailsClaudeCodeService'
import { FakeClaudeCodeService } from './FakeClaudeCodeService'

class FakeClaudeCodeBindings implements ClaudeCodeBindings {
  connected = false
  readonly backend = new FakeClaudeCodeService()

  sentState: string | null = null

  async Registration(): Promise<SentRegistration> {
    const registration = await this.backend.registration()
    return { ...registration, state: this.sentState ?? registration.state }
  }

  Replace(seen: string): Promise<void> {
    return this.backend.replace(seen)
  }

  Register(): Promise<void> {
    return this.backend.register()
  }

  Unregister(): Promise<void> {
    return this.backend.unregister()
  }

  async AgentConnected(): Promise<boolean> {
    return this.connected
  }
}

class FakeIntervalTimers implements IntervalTimers {
  readonly ticks = new Map<number, () => void>()

  setInterval(tick: () => void): number {
    this.ticks.set(1, tick)
    return 1
  }

  clearInterval(id: number): void {
    this.ticks.delete(id)
  }
}

const settle = () => new Promise((resolve) => setTimeout(resolve))

test('registers and unregisters through the backend', async () => {
  const service = createWailsClaudeCodeService(
    new FakeClaudeCodeBindings(),
    new FakeIntervalTimers(),
  )
  await service.register()
  expect((await service.registration()).state).toBe('registered')
  await service.unregister()
  expect((await service.registration()).state).toBe('not_registered')
  await service.replace('/old')
  expect((await service.registration()).state).toBe('registered')
})

test('asks about the agent at once and on every tick until stopped', async () => {
  const bindings = new FakeClaudeCodeBindings()
  const timers = new FakeIntervalTimers()
  const heard: boolean[] = []
  const service = createWailsClaudeCodeService(bindings, timers)
  const stop = service.watchAgentConnection((connected) => heard.push(connected))
  await settle()
  bindings.connected = true
  timers.ticks.get(1)?.()
  await settle()
  stop()
  expect(heard).toEqual([false, true])
  expect(timers.ticks.size).toBe(0)
})

test('takes a state it does not know for unknown', async () => {
  const bindings = new FakeClaudeCodeBindings()
  bindings.sentState = 'something_new'
  const service = createWailsClaudeCodeService(bindings, new FakeIntervalTimers())
  expect((await service.registration()).state).toBe('unknown')
})
