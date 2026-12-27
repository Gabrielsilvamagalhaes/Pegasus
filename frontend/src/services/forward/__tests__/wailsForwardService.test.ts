import { expect, test } from 'vitest'
import type { Forward, ForwardDetails, ForwardStatus } from '../../../types/forward/forward'
import {
  type BoundForwardStatus,
  createWailsForwardService,
  type ForwardBindings,
  type ForwardEventSource,
} from '../wailsForwardService'

const details: ForwardDetails = { label: 'db', localPort: 1, remoteHost: 'db', remotePort: 2 }
const saved: Forward = { ...details, id: 'f', hostId: 'h' }

class FakeForwardBindings implements ForwardBindings {
  readonly calls: string[] = []
  running: BoundForwardStatus[] | null = null

  async ListForwards(): Promise<Forward[] | null> {
    return null
  }
  async CreateForward(): Promise<Forward> {
    return saved
  }
  async UpdateForward(): Promise<Forward> {
    return saved
  }
  async DeleteForward(id: string): Promise<void> {
    this.calls.push(`delete ${id}`)
  }
  async StartForward(id: string): Promise<void> {
    this.calls.push(`start ${id}`)
  }
  async StopForward(id: string): Promise<void> {
    this.calls.push(`stop ${id}`)
  }
  async ForwardStatuses(): Promise<BoundForwardStatus[] | null> {
    return this.running
  }
}

class FakeForwardEvents implements ForwardEventSource {
  emit: (data: BoundForwardStatus) => void = () => {}

  On(_name: 'forward:changed', listener: (event: { data: BoundForwardStatus }) => void) {
    this.emit = (data) => listener({ data })
    return () => {}
  }
}

test('passes calls through and fills what Go leaves out', async () => {
  const bindings = new FakeForwardBindings()
  const service = createWailsForwardService(bindings, new FakeForwardEvents())
  expect(await service.list('h')).toEqual([])
  expect(await service.statuses()).toEqual([])
  expect(await service.create('h', details)).toEqual(saved)
  expect(await service.update('f', details)).toEqual(saved)
  await service.start('f')
  await service.stop('f')
  await service.delete('f')
  expect(bindings.calls).toEqual(['start f', 'stop f', 'delete f'])
  bindings.running = [{ forwardId: 'f', state: 'active' }]
  expect(await service.statuses()).toEqual([
    { forwardId: 'f', state: 'active', code: '', params: {} },
  ])
})

test('announces changes and rejects an unknown state', () => {
  const events = new FakeForwardEvents()
  const heard: ForwardStatus[] = []
  createWailsForwardService(new FakeForwardBindings(), events).onChanged((s) => heard.push(s))
  events.emit({ forwardId: 'f', state: 'failed', code: 'forward.x', params: { port: '80' } })
  expect(heard[0]?.params).toEqual({ port: '80' })
  expect(() => events.emit({ forwardId: 'f', state: 'odd' })).toThrow('expected stopped')
})
