import type { TerminalSessionId } from '../terminal/terminal'

/**
 * Why the user has to act at the prompt of sudo: SudoPromptState in Go. Empty means
 * that nothing is asked. `ticket_left` is about no prompt: sudo may ask for no
 * password for some minutes. Each other value has a message under `sudo.prompt`.
 */
export type SudoPromptState =
  | ''
  | 'missing'
  | 'rejected'
  | 'unreadable'
  | 'spent'
  | 'withheld'
  | 'unconfirmed'
  | 'not_approved'
  | 'ticket_left'

/** The prompt of sudo in one terminal of the agent. It holds no secret. */
export interface SudoPrompt {
  sessionId: TerminalSessionId
  state: SudoPromptState
}

/**
 * Whether it is known to be sudo that waits, for a command the user approved.
 * Otherwise whatever asks may want the password for itself.
 *
 * @example if (isSudoItself(prompt.state)) terminalInput.focus()
 */
export function isSudoItself(state: SudoPromptState): boolean {
  return !['', 'unconfirmed', 'not_approved', 'ticket_left'].includes(state)
}
