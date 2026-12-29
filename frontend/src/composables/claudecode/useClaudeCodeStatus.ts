import { type ComputedRef, computed } from 'vue'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'
import type { ClaudeCodeRegistrationState } from './useClaudeCodeRegistration'

/** What a registration comes down to, for the places that show it. */
export interface ClaudeCodeStatus {
  /** Null until it is known, and where there is no `claude` to ask. */
  state: ComputedRef<ClaudeCodeRegistration['state'] | null>
  /** Something went wrong, or stands in the way, that only the user can settle. */
  needsAttention: ComputedRef<boolean>
}

/**
 * Sums a registration up.
 *
 * @example const { state, needsAttention } = useClaudeCodeStatus(store.registrationOf(service))
 */
export function useClaudeCodeStatus({
  registration,
  failure,
  lostEntries,
}: Pick<
  ClaudeCodeRegistrationState,
  'registration' | 'failure' | 'lostEntries'
>): ClaudeCodeStatus {
  const state = computed(() => (registration.value?.cliFound ? registration.value.state : null))
  const needsAttention = computed(
    () =>
      failure.value !== null ||
      lostEntries.value.length > 0 ||
      registration.value?.relayPath === '' ||
      state.value === 'other_command' ||
      state.value === 'other_scope',
  )
  return { state, needsAttention }
}
