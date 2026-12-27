import { expect, test } from 'vitest'
import { createWailsPanicService, type PanicBindings } from '../wailsPanicService'

class FakePanicBindings implements PanicBindings {
  calls: string[] = []

  async PanicStatus() {
    this.calls.push('PanicStatus')
    return { blocked: true, saved: true }
  }

  async BlockAgent() {
    this.calls.push('BlockAgent')
  }

  async UnblockAgent() {
    this.calls.push('UnblockAgent')
  }

  async InterruptAgentSessions() {
    this.calls.push('InterruptAgentSessions')
    return 3
  }
}

test('passes every call to the backend', async () => {
  const bindings = new FakePanicBindings()
  const service = createWailsPanicService(bindings)
  expect(await service.status()).toEqual({ blocked: true, saved: true })
  await service.block()
  await service.unblock()
  expect(await service.interruptAgentSessions()).toBe(3)
  expect(bindings.calls).toEqual([
    'PanicStatus',
    'BlockAgent',
    'UnblockAgent',
    'InterruptAgentSessions',
  ])
})
