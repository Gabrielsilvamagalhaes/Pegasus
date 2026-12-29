import { expect, test } from 'vitest'
import { ref } from 'vue'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import type { ClaudeCodeRegistration } from '../../../types/claudecode/claudeCode'
import { useClaudeCodeStatus } from '../useClaudeCodeStatus'

function statusOf(changes: Partial<ClaudeCodeRegistration> = {}, code = '') {
  const { state, needsAttention } = useClaudeCodeStatus({
    registration: ref({ ...new FakeClaudeCodeService().state, ...changes }),
    failure: ref(code ? { code, detail: 'x', params: {} } : null),
    lostEntries: ref([]),
  })
  return [state.value, needsAttention.value]
}

test('tells the state only where there is a claude to ask', () => {
  expect(statusOf({ state: 'registered' })).toEqual(['registered', false])
  expect(statusOf({ state: 'registered', cliFound: false })).toEqual([null, false])
})

test('asks for attention where only the user can go on', () => {
  expect(statusOf({ state: 'other_command' })[1]).toBe(true)
  expect(statusOf({ state: 'other_scope' })[1]).toBe(true)
  expect(statusOf({ relayPath: '' })[1]).toBe(true)
  expect(statusOf({}, 'claudecode.command_failed')[1]).toBe(true)
})
