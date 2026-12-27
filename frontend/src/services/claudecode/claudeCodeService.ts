import type { InjectionKey } from 'vue'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * The registration of Pegasus in Claude Code. Every call rejects with an error
 * that `readCallFailure` understands.
 */
export interface ClaudeCodeService {
  registration(): Promise<ClaudeCodeRegistration>
  register(): Promise<void>
  unregister(): Promise<void>
  /** Registers over the entry that runs `seen`, which the user agreed to remove. */
  replace(seen: string): Promise<void>
  /** Tells the listener, now and then again, whether an agent is connected. */
  watchAgentConnection(listener: (connected: boolean) => void): Unsubscribe
}

/**
 * Injects the Claude Code service.
 *
 * @example const service = inject(claudeCodeServiceKey, null)
 */
export const claudeCodeServiceKey: InjectionKey<ClaudeCodeService> = Symbol('ClaudeCodeService')
