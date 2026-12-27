import { type ComputedRef, computed, type ShallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import type { ClaudeCodeRecovery } from '../../types/claudecode/claudeCode'
import type { LostEntry } from './useClaudeCodeRegistration'

/**
 * The commands to show after failed replacements: how to check or replace,
 * from the last failure, and then how to restore each lost entry.
 *
 * @example const recoveries = useClaudeCodeRecoveries(failure, lostEntries)
 */
export function useClaudeCodeRecoveries(
  failure: ShallowRef<CallFailure | null>,
  lostEntries: ShallowRef<LostEntry[]>,
): ComputedRef<ClaudeCodeRecovery[]> {
  const { t } = useI18n()
  const fromFailure = (param: string, intro: string): ClaudeCodeRecovery[] => {
    const command = failure.value?.params[param]
    return command ? [{ intro: t(intro), command, dismissible: false }] : []
  }
  return computed(() => [
    ...fromFailure('check', 'claudecode.checkBy'),
    ...fromFailure('replaceBy', 'claudecode.replaceBy'),
    ...lostEntries.value.map(({ seen, restore }) => ({
      intro: t('claudecode.restoreBy', { command: seen }),
      command: restore,
      dismissible: true,
    })),
  ])
}
