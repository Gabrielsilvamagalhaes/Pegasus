import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { FakePanicService } from '../../../services/panic/__tests__/FakePanicService'
import { type Panic, usePanic } from '../usePanic'

function start(service: FakePanicService): Panic {
  let panic: Panic | undefined
  mount(
    defineComponent(() => {
      panic = usePanic(service)
      return () => h('p')
    }),
  )
  if (!panic) throw new Error('usePanic did not run; expected setup to run on mount')
  return panic
}

test('reads the saved block when it starts', async () => {
  const service = new FakePanicService()
  service.current = { blocked: true, saved: true }
  const panic = start(service)
  await flushPromises()
  expect(panic.status.value.blocked).toBe(true)
  expect(panic.offering.value).toBe(false)
})

test('a slow first read does not undo a press', async () => {
  const service = new FakePanicService()
  let answer = () => {}
  service.statusGate = new Promise((resolve) => {
    answer = resolve
  })
  const panic = start(service)
  const pressed = panic.press()
  expect(panic.status.value.blocked).toBe(true)
  answer()
  await pressed
  await flushPromises()
  expect(panic.status.value.blocked).toBe(true)
})

test('keeps the block when the backend cannot be read after a press', async () => {
  const service = new FakePanicService()
  service.failures = { status: new Error('gone'), block: new Error('disk full') }
  const panic = start(service)
  await panic.press()
  expect(panic.status.value).toEqual({ blocked: true, saved: false })
  expect(panic.failure.value?.detail).toBe('disk full')
})

test('sends Ctrl+C only when asked to', async () => {
  const service = new FakePanicService()
  const panic = start(service)
  await panic.press()
  expect(service.calls).not.toContain('interruptAgentSessions')
  await panic.interrupt()
  expect(panic.interrupted.value).toBe(2)
  expect(panic.offering.value).toBe(false)
})

test('follows a stop from the system tray, and offers Ctrl+C', async () => {
  const service = new FakePanicService()
  const panic = start(service)
  await flushPromises()
  service.stopFromTray()
  await flushPromises()
  expect([panic.status.value.blocked, panic.offering.value]).toEqual([true, true])
  panic.offering.value = false
  service.stopFromTray()
  await flushPromises()
  expect(panic.offering.value).toBe(false)
})

test('stays blocked when unblocking fails', async () => {
  const service = new FakePanicService()
  service.failures = { unblock: new Error('disk full') }
  const panic = start(service)
  await panic.press()
  await panic.unblock()
  expect(panic.status.value.blocked).toBe(true)
  expect(panic.failure.value?.detail).toBe('disk full')
})
