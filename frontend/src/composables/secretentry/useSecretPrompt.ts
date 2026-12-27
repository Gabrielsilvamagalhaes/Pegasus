import { onMounted, type Ref } from 'vue'
import { isFieldFocused } from '../../services/credentials/fieldInUse'
import { type SecretEntry, useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useSecretDeparture } from './useSecretDeparture'

/** A tab and all that is in it, as SessionPanel marks it. */
const tabPanel = '[data-panel]'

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
  /**
   * Asked once, as the dialog appears: whether the user is waiting for exactly
   * this one. Without it the dialog opens without the focus.
   */
  takesFocus?(): boolean
}

/** The events of a secret dialog. */
export interface SecretPromptControl {
  onSecretSubmit(): void
  onSecretInput(): void
  onDismissClick(): void
}

/** Registers the dialog, which only then has a place, and focuses it if awaited. */
function useAppearance(
  { form, input }: SecretPromptElements,
  entry: SecretEntry,
  takesFocus: () => boolean,
): void {
  const entries = useSecretEntryStore()
  onMounted(() => {
    const isHidden = entries.interrupted !== null || !!form.value?.closest('[inert]')
    entries.open(entry, form.value?.closest(tabPanel) ? 'tab' : 'window')
    if (!isHidden && !isFieldFocused() && takesFocus()) input.value?.focus()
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
  { answer, dismiss, takesFocus = () => false }: SecretPromptCalls,
): SecretPromptControl {
  useAppearance(elements, entry, takesFocus)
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
