import { expect, test } from 'vitest'
import {
  createWailsMonitoringService,
  type MonitoringBindings,
  type SentReading,
} from '../wailsMonitoringService'
import { serverReading } from './FakeMonitoringService'

class FakeMonitoringBindings implements MonitoringBindings {
  readonly asked: string[] = []
  constructor(private readonly sent: SentReading) {}

  async ReadServer(id: string): Promise<SentReading> {
    this.asked.push(id)
    return this.sent
  }
}

test('asks about the session and hands on the reading', async () => {
  const bindings = new FakeMonitoringBindings(serverReading())
  expect(await createWailsMonitoringService(bindings).readServer('a')).toEqual(serverReading())
  expect(bindings.asked).toEqual(['a'])
})

test('a list that Go leaves out is empty', async () => {
  const { cpu } = serverReading()
  const sent = { ...serverReading(), cpu: { ...cpu, load: null }, filesystems: null }
  const reading = await createWailsMonitoringService(new FakeMonitoringBindings(sent)).readServer(
    'a',
  )
  expect([reading.cpu.load, reading.filesystems]).toEqual([[], []])
})
