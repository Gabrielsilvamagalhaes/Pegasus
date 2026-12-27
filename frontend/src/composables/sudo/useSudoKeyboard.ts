import { type Ref, watch } from 'vue'
import { isFieldInUse } from '../../services/credentials/fieldInUse'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { isSudoItself, type SudoPromptState } from '../../types/sudo/sudoPrompt'

/** The textarea a terminal reads the keyboard from, in the tab that `inside` is in. */
function terminalInputOf(inside: HTMLElement | null): HTMLTextAreaElement | null {
  const panel = inside?.closest('[data-panel]')
  return panel?.querySelector<HTMLTextAreaElement>('.screen textarea') ?? null
}

/**
 * Gives the keyboard to the terminal when sudo waits there for the user. It is the
 * one exception to the rule that nothing the agent causes takes the focus: the user
 * approved this sudo a moment ago, in this tab. So it only happens while the tab is
 * on screen in the window they use, for a prompt that is sudo itself, and never
 * takes the focus from a field, another terminal or a secret being asked for
 * (issue #18).
 *
 * @example useSudoKeyboard(banner, state, () => isShown.value)
 */
export function useSudoKeyboard(
  inside: Readonly<Ref<HTMLElement | null>>,
  state: Readonly<Ref<SudoPromptState>>,
  isShown: () => boolean,
): void {
  const entries = useSecretEntryStore()
  const isFree = () => document.hasFocus() && !isFieldInUse() && !entries.held
  // After the update: the prompt of the approval has left the tab by then.
  watch(
    state,
    (asked) => {
      if (isSudoItself(asked) && isShown() && isFree()) terminalInputOf(inside.value)?.focus()
    },
    { flush: 'post' },
  )
}
