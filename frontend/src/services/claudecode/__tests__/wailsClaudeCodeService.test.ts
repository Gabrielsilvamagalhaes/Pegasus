import { expect, test } from 'vitest'
import type { ClaudeCodeRegistration } from '../../../types/claudecode/claudeCode'
import {
  type ClaudeCodeBindings,
  createWailsClaudeCodeService,
  type IntervalTimers,
} from '../wailsClaudeCodeService'
import { FakeClaudeCodeService } from './FakeClaudeCodeService'

class FakeClaudeCodeBindings implements ClaudeCodeBindings {
  connected = false
  readonly backend = new FakeClaudeCodeService()

  Registration(): Promise<ClaudeCodeRegistration> {
    return this.backend.registration()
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
  expect((await service.registration()).registered).toBe(true)
  await service.unregister()
  expect((await service.registration()).registered).toBe(false)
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
