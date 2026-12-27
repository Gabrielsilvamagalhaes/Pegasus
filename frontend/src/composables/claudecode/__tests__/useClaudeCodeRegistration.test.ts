import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import { useClaudeCodeRegistration } from '../useClaudeCodeRegistration'

async function open(service: FakeClaudeCodeService) {
  const scope = effectScope()
  const state = scope.run(() => useClaudeCodeRegistration(service))
  if (!state) throw new Error('scope did not run')
  await flushPromises()
  return { scope, state }
}

test('toggle registers, and removes once registered', async () => {
  const service = new FakeClaudeCodeService()
  const { state } = await open(service)
  await state.toggle()
  expect(state.registration.value?.state).toBe('registered')
  await state.toggle()
  expect(state.registration.value?.state).toBe('not_registered')
  expect(service.calls).toEqual(['register', 'unregister'])
})

test('a failed command keeps its failure and is not running any more', async () => {
  const service = new FakeClaudeCodeService()
  const cause = { code: 'claudecode.command_failed', detail: 'exit status 1' }
  service.commandError = new Error('x', { cause })
  const { state } = await open(service)
  await state.toggle()
  expect(state.failure.value?.code).toBe('claudecode.command_failed')
  expect(state.busy.value).toBe(false)
})

test('watches the agent only while the scope lives', async () => {
  const service = new FakeClaudeCodeService()
  const { scope, state } = await open(service)
  service.connect(true)
  expect(state.agentConnected.value).toBe(true)
  scope.stop()
  expect(service.listeners.size).toBe(0)
})

test('replace passes the command the user saw', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const { state } = await open(service)
  await state.replace('/old')
  expect(service.calls).toEqual(['replace /old'])
  expect(state.registration.value?.state).toBe('registered')
})

test('the command that restores a lost entry outlasts the failure until it is back', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const cause = { code: 'claudecode.restore_failed', detail: 'x', params: { restore: 'add old' } }
  service.lostEntryError = new Error('x', { cause })
  const { state } = await open(service)
  await state.replace('/old')
  await state.refresh()
  expect(state.failure.value).toBeNull()
  expect(state.restoreCommand.value).toBe('add old')
  service.state.state = 'other_command'
  await state.refresh()
  expect(state.restoreCommand.value).toBe('')
})
