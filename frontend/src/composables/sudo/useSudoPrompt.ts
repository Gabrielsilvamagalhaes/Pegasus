import { onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import type { SudoService } from '../../services/sudo/sudoService'
import type { SudoPrompt, SudoPromptState } from '../../types/sudo/sudoPrompt'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * What the prompt of sudo in one terminal of the agent wants from the user, also
 * when it appeared before the tab was drawn.
 *
 * @example const state = useSudoPrompt(service, props.tab.sessionId)
 */
export function useSudoPrompt(
  service: SudoService,
  sessionId: TerminalSessionId,
): Readonly<ShallowRef<SudoPromptState>> {
  const state = shallowRef<SudoPromptState>('')
  // A change is newer than a list that was on its way.
  let isKnown = false
  function note(prompt: SudoPrompt | undefined): void {
    if (prompt?.sessionId !== sessionId) return
    isKnown = true
    state.value = prompt.state
  }
  onScopeDispose(service.onPromptChanged(note))
  service
    .listPrompts()
    .then((prompts) => {
      if (!isKnown) note(prompts.find((listed) => listed.sessionId === sessionId))
    })
    .catch((error) => {
      console.info(JSON.stringify({ event: 'sudo_prompt_list_failed', reason: String(error) }))
    })
  return state
}
