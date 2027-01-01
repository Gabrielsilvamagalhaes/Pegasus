import { expect, test } from 'vitest'
import type { SystemdChange, SystemdOutcome } from '../../../types/systemd/systemd'
import type { TerminalSize } from '../../../types/terminal/terminal'
import { createWailsSystemdService, type SystemdBindings } from '../wailsSystemdService'
import { systemdUnit } from './FakeSystemdService'

class FakeSystemdBindings implements SystemdBindings {
  readonly calls: unknown[][] = []
  services: Awaited<ReturnType<SystemdBindings['SystemdOverview']>>['services'] = null

  async SystemdOverview() {
    return { version: '255', mayAct: true, services: this.services }
  }

  async ChangeSystemdService(...call: [string, SystemdChange]): Promise<SystemdOutcome> {
    this.calls.push(call)
    return { aftermath: { hasFailed: true, seconds: 2 }, keepFailure: '' }
  }

  async FollowSystemdLogs(...call: [string, string, string, TerminalSize]): Promise<string> {
    this.calls.push(call)
    return 'logs'
  }
}

test('a list that Go leaves out is empty', async () => {
  const bindings = new FakeSystemdBindings()
  const service = createWailsSystemdService(bindings)
  expect(await service.overview('s')).toEqual({ version: '255', mayAct: true, services: [] })
  bindings.services = [{ ...systemdUnit('nginx'), lastLines: null }]
  expect((await service.overview('s')).services).toEqual([systemdUnit('nginx')])
})

test('hands over what the user asked for', async () => {
  const bindings = new FakeSystemdBindings()
  const service = createWailsSystemdService(bindings)
  const change = { action: 'stop', unit: 'a.service', password: '', keepPassword: false } as const
  const size = { columns: 80, rows: 24 }
  expect((await service.change('s', change)).aftermath.seconds).toBe(2)
  expect(await service.followLogs('s', 'a.service', 'a', size)).toBe('logs')
  expect(bindings.calls).toEqual([
    ['s', change],
    ['s', 'a.service', 'a', size],
  ])
})
