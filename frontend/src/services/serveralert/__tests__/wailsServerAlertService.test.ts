import { expect, test } from 'vitest'
import type { AlertLimits } from '../../../types/serveralert/serverAlert'
import type { TerminalTarget } from '../../../types/terminal/terminal'
import {
  createWailsServerAlertService,
  type SentAlert,
  type ServerAlertBindings,
  type ServerAlertEventSource,
} from '../wailsServerAlertService'
import { alertLimits, serverAlert } from './FakeServerAlertService'

class FakeServerAlertBindings implements ServerAlertBindings {
  readonly saved: unknown[] = []

  async ListServerAlerts() {
    return null
  }

  async ServerLimits() {
    return { ...alertLimits(), isOwn: false }
  }

  async SaveSharedLimits(limits: AlertLimits) {
    this.saved.push(limits)
  }

  async SaveOwnLimits(server: TerminalTarget, limits: AlertLimits) {
    this.saved.push([server, limits])
  }

  async UseSharedLimits(server: TerminalTarget) {
    this.saved.push(server)
  }

  async ServerAlertNotices() {
    return true
  }

  async SetServerAlertNotices(isEnabled: boolean) {
    this.saved.push(isEnabled)
  }
}

class FakeServerAlertEvents implements ServerAlertEventSource {
  readonly listeners = new Map<string, (event: { data: { alerts: SentAlert[] | null } }) => void>()

  On(name: string, listener: (event: { data: { alerts: SentAlert[] | null } }) => void) {
    this.listeners.set(name, listener)
    return () => {
      this.listeners.delete(name)
    }
  }
}

const place = { user: 'root', address: '10.0.0.2', port: 22, name: 'db-1' }
const target = { user: 'root', address: '10.0.0.2', port: 22 }

test('sends a server and its limits without what Go does not know', async () => {
  const bindings = new FakeServerAlertBindings()
  const service = createWailsServerAlertService(bindings, new FakeServerAlertEvents())
  const limits = { ...alertLimits(), isOwn: true }
  await service.saveShared(limits)
  await service.saveOwn(place, limits)
  await service.useShared(place)
  await service.saveNotices(false)
  expect(bindings.saved).toEqual([alertLimits(), [target, alertLimits()], target, false])
})

test('no alerts are an empty list', async () => {
  const service = createWailsServerAlertService(
    new FakeServerAlertBindings(),
    new FakeServerAlertEvents(),
  )
  expect(await service.list()).toEqual([])
})

test('tells of news until unsubscribed', () => {
  const events = new FakeServerAlertEvents()
  const service = createWailsServerAlertService(new FakeServerAlertBindings(), events)
  const told: unknown[] = []
  const stops = [
    service.onChanged(() => told.push('changed')),
    service.onRaised((alerts) => told.push(alerts)),
  ]
  const event = { data: { alerts: [serverAlert()] } }
  events.listeners.get('serveralert:changed')?.(event)
  events.listeners.get('serveralert:raised')?.(event)
  expect(told).toEqual(['changed', [serverAlert()]])
  for (const stop of stops) stop()
  expect(events.listeners.size).toBe(0)
})
