import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { type ComputedRef, defineComponent, shallowRef } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import type { CallFailure } from '../../../services/callFailure'
import type { ClaudeCodeRecovery } from '../../../types/claudecode/claudeCode'
import { useClaudeCodeRecoveries } from '../useClaudeCodeRecoveries'
import type { LostEntry } from '../useClaudeCodeRegistration'

test('lists the command to check before those that restore', () => {
  const params = { check: 'check it' }
  const failure = shallowRef<CallFailure | null>({ code: 'c.x', detail: '', params })
  const lost = shallowRef<LostEntry[]>([{ seen: '/old', restore: 'add old' }])
  let recoveries: ComputedRef<ClaudeCodeRecovery[]> | undefined
  const Host = defineComponent({
    setup() {
      recoveries = useClaudeCodeRecoveries(failure, lost)
      return () => null
    },
  })
  mount(Host, { global: { plugins: [createTranslations()] } })
  expect(recoveries?.value.map((entry) => [entry.command, entry.dismissible])).toEqual([
    ['check it', false],
    ['add old', true],
  ])
  failure.value = null
  expect(recoveries?.value.map((entry) => entry.command)).toEqual(['add old'])
})
