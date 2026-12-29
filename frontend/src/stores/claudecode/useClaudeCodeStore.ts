import { defineStore } from 'pinia'
import { effectScope } from 'vue'
import {
  type ClaudeCodeRegistrationState,
  useClaudeCodeRegistration,
} from '../../composables/claudecode/useClaudeCodeRegistration'
import type { ClaudeCodeService } from '../../services/claudecode/claudeCodeService'

/** One registration for every place that shows it. */
export interface ClaudeCodeStore {
  /** Reads the registration for the first caller. Later ones share what it follows. */
  registrationOf(service: ClaudeCodeService): ClaudeCodeRegistrationState
}

/**
 * Whether Pegasus is registered in Claude Code, for the sidebar and the chat: connecting
 * in one shows in the other. It lives as long as the window.
 *
 * @example const { registration, toggle } = useClaudeCodeStore().registrationOf(service)
 */
export const useClaudeCodeStore = defineStore('claudeCode', (): ClaudeCodeStore => {
  // Detached: the component that asks first may leave before the others.
  const scope = effectScope(true)
  let shared: ClaudeCodeRegistrationState | undefined
  return {
    registrationOf: (service) => {
      shared ??= scope.run(() => useClaudeCodeRegistration(service))
      if (!shared) throw new Error('claude code registration: stopped; expected a live window')
      return shared
    },
  }
})
