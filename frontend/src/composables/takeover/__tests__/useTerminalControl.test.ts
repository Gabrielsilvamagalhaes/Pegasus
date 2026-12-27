import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { useTerminalControl } from '../useTerminalControl'

function follow(service: FakeTakeoverService) {
  const scope = effectScope()
  const control = scope.run(() => useTerminalControl(service, 'agents'))
  if (!control) throw new Error('scope returned nothing; expected the control')
  return { scope, controller: () => control.value.controller }
}

test('starts with the agent and knows what happened before the tab was drawn', async () => {
  const { controller } = follow(new FakeTakeoverService([userControl()]))
  expect(controller()).toBe('agent')
  await flushPromises()
  expect(controller()).toBe('user')
})

test('hears of its own terminal only, until its scope ends', () => {
  const service = new FakeTakeoverService()
  const { scope, controller } = follow(service)
  service.change(userControl({ sessionId: 'other' }))
  expect(controller()).toBe('agent')
  service.change(userControl())
  expect(controller()).toBe('user')
  scope.stop()
  expect(service.listening).toBe(0)
})

test('a list that was on its way does not undo a change', async () => {
  const service = new FakeTakeoverService([userControl({ controller: 'agent' })])
  const { controller } = follow(service)
  service.change(userControl())
  await flushPromises()
  expect(controller()).toBe('user')
})
