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
  expect(state.registration.value?.registered).toBe(true)
  await state.toggle()
  expect(state.registration.value?.registered).toBe(false)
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
