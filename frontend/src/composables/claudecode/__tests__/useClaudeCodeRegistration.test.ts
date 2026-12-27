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
  const state = await loseEntry(service)
  await state.refresh()
  expect(state.failure.value).toBeNull()
  expect(state.lostEntries.value).toEqual([{ seen: '/old', restore: 'add old' }])
  service.state.state = 'other_command'
  await state.refresh()
  expect(state.lostEntries.value).toEqual([])
})

function failureOf(code: string, params: Record<string, string>): Error {
  return new Error('x', { cause: { code, detail: 'x', params } })
}

async function loseEntry(service: FakeClaudeCodeService) {
  service.lostEntryError = failureOf('claudecode.restore_failed', { restore: 'add old' })
  const { state } = await open(service)
  await state.replace('/old')
  service.lostEntryError = null
  return state
}

async function registerOther(
  service: FakeClaudeCodeService,
  state: Awaited<ReturnType<typeof open>>['state'],
) {
  service.state.state = 'other_command'
  service.state.foundCommand = '/b'
  await state.refresh()
}

test.each(['changed', 'restored', 'not_restorable'])(
  'another replacement ending %s keeps the command of the lost entry',
  async (code) => {
    const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
    const state = await loseEntry(service)
    await registerOther(service, state)
    service.commandError = failureOf(`claudecode.${code}`, {})
    await state.replace('/b')
    expect(state.lostEntries.value).toEqual([{ seen: '/old', restore: 'add old' }])
  },
)

test('every lost entry keeps its command, through a later registration', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const state = await loseEntry(service)
  await registerOther(service, state)
  service.lostEntryError = failureOf('claudecode.restore_failed', { restore: 'add b' })
  await state.replace('/b')
  await state.toggle()
  expect(state.registration.value?.state).toBe('registered')
  expect(state.lostEntries.value.map((entry) => entry.restore)).toEqual(['add old', 'add b'])
})

test('a dismissed command leaves the screen', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const state = await loseEntry(service)
  state.dismiss('add old')
  expect(state.lostEntries.value).toEqual([])
})
