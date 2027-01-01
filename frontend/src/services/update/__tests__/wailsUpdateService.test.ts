import { expect, test } from 'vitest'
import {
  createWailsUpdateService,
  type SentUpdateState,
  type UpdateBindings,
  type UpdateEventSource,
} from '../wailsUpdateService'
import { updateState } from './FakeUpdateService'

class FakeUpdateBindings implements UpdateBindings {
  calls: string[] = []
  sent: SentUpdateState = updateState()

  async UpdateState() {
    return this.sent
  }

  async CheckForUpdate() {
    this.calls.push('CheckForUpdate')
  }

  async InstallUpdate() {
    this.calls.push('InstallUpdate')
  }

  async CancelUpdateDownload() {
    this.calls.push('CancelUpdateDownload')
  }

  async SetAutomaticUpdateChecks(automatic: boolean) {
    this.calls.push(`SetAutomaticUpdateChecks ${automatic}`)
  }

  async RestartPegasus(agreedSessions: number) {
    this.calls.push(`RestartPegasus ${agreedSessions}`)
  }
}

class FakeUpdateEvents implements UpdateEventSource {
  listener: (() => void) | null = null

  On(_name: 'update:changed', listener: () => void) {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

test('passes every call to the backend', async () => {
  const bindings = new FakeUpdateBindings()
  const service = createWailsUpdateService(bindings, new FakeUpdateEvents())
  await service.check()
  await service.install()
  await service.cancelDownload()
  await service.setAutomatic(false)
  await service.restart(2)
  expect(bindings.calls).toEqual([
    'CheckForUpdate',
    'InstallUpdate',
    'CancelUpdateDownload',
    'SetAutomaticUpdateChecks false',
    'RestartPegasus 2',
  ])
})

test('reads the state, a failure without params included', async () => {
  const bindings = new FakeUpdateBindings()
  const service = createWailsUpdateService(bindings, new FakeUpdateEvents())
  expect(await service.state()).toEqual(updateState())
  bindings.sent = {
    ...updateState(),
    phase: 'dancing',
    failure: { code: 'update.check', detail: 'offline' },
  }
  expect(await service.state()).toEqual(
    updateState({ failure: { code: 'update.check', detail: 'offline', params: {} } }),
  )
})

test('reads what is new, a kind it does not know included', async () => {
  const bindings = new FakeUpdateBindings()
  const service = createWailsUpdateService(bindings, new FakeUpdateEvents())
  const change = { kind: 'dancing', title: 'A', text: 'a.' }
  const day = '2027-01-02'
  bindings.sent = {
    ...updateState(),
    news: [
      { version: '0.3.0', published: day, changes: [change] },
      { version: '0.2.0', published: day, changes: null },
    ],
  }
  expect((await service.state()).news).toEqual([
    { version: '0.3.0', published: day, changes: [{ ...change, kind: 'improved' }] },
    { version: '0.2.0', published: day, changes: [] },
  ])
  bindings.sent = { ...updateState(), news: null }
  expect((await service.state()).news).toEqual([])
})

test('tells of changes until it is unsubscribed', () => {
  const events = new FakeUpdateEvents()
  let told = 0
  const stop = createWailsUpdateService(new FakeUpdateBindings(), events).onChanged(() => told++)
  events.listener?.()
  expect(told).toBe(1)
  stop()
  expect(events.listener).toBeNull()
})
