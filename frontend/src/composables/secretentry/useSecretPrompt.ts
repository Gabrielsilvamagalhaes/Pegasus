import { onMounted, type Ref } from 'vue'
import { isFieldFocused } from '../../services/credentials/fieldInUse'
import { type SecretEntry, useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useSecretDeparture } from './useSecretDeparture'

/** A pause this long in the typing means that the next key is a new decision. */
const typingPauseMs = 1000

/** The elements of a secret dialog. */
export interface SecretPromptElements {
  form: Readonly<Ref<HTMLFormElement | null>>
  input: Readonly<Ref<HTMLInputElement | null>>
}

/** What becomes of the secret. Each resolves to whether it was accepted. */
export interface SecretPromptCalls {
  /** Never called with an empty secret. */
  answer(secret: string): Promise<boolean>
  dismiss(): Promise<boolean>
}

/** The events of a secret dialog. */
export interface SecretPromptControl {
  onSecretSubmit(): void
  onSecretInput(): void
  onDismissClick(): void
}

/** Takes the focus only from nothing, and only if nobody is typing blindly. */
function useFreeFocus({ form, input }: SecretPromptElements): void {
  const entries = useSecretEntryStore()
  onMounted(() => {
    const isHidden = entries.interrupted !== null || !!form.value?.closest('[inert]')
    const isTyping = Date.now() - entries.lastKeyAt <= typingPauseMs
    if (!isHidden && !isTyping && !isFieldFocused()) input.value?.focus()
  })
}

/**
 * The behaviour of every dialog that asks for a secret. The secret goes from
 * the element to `answer`, and is never state.
 *
 * @example const { onSecretSubmit } = useSecretPrompt({ form, input }, entry, { answer, dismiss })
 */
export function useSecretPrompt(
  elements: SecretPromptElements,
  entry: SecretEntry,
  { answer, dismiss }: SecretPromptCalls,
): SecretPromptControl {
  useSecretEntryStore().open(entry)
  useFreeFocus(elements)
  const { decide, undecide } = useSecretDeparture(elements.form, () => entry)
  function onSecretSubmit(): void {
    const input = elements.input.value
    // An empty answer, as from a held Enter, would spend a try on the server.
    if (!input?.value) return
    const outcome = answer(input.value)
    input.value = ''
    decide(outcome)
  }
  return { onSecretSubmit, onSecretInput: undecide, onDismissClick: () => decide(dismiss()) }
}
