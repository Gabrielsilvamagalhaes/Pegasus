import { onBeforeUnmount, onMounted, type Ref } from 'vue'
import type { SecretEntry } from '../../stores/credentials/useSecretEntryStore'
import { type SecretDeparture, useSecretDeparture } from './useSecretDeparture'

/**
 * Protects an optional secret field inside a larger form the user opened, such
 * as the password in the host form. `section` is any element around the field.
 * Submitting the form is the user's decision, until they type in it again. So is Escape
 * in a dialog around it, which tells of it with `cancel` before it closes. What is returned tells of any other decision, such as a
 * button that gives the question up.
 *
 * @example useFormSecret(section, () => ({ id: 'saved-password', name: host.name }))
 */
export function useFormSecret(
  section: Readonly<Ref<HTMLElement | null>>,
  entry: () => SecretEntry,
): SecretDeparture {
  const { decide, undecide } = useSecretDeparture(section, entry)
  function onDialogCancel({ target }: Event): void {
    if (target instanceof Node && target.contains(section.value)) decide(Promise.resolve(true))
  }
  function onFormEvent({ type, target }: Event): void {
    const form = section.value?.closest('form')
    if (!(target instanceof Node) || !form?.contains(target)) return
    if (type === 'submit') decide(Promise.resolve(true))
    else undecide()
  }
  onMounted(() => {
    for (const name of ['submit', 'input']) window.addEventListener(name, onFormEvent, true)
    window.addEventListener('cancel', onDialogCancel, true)
  })
  onBeforeUnmount(() => {
    for (const name of ['submit', 'input']) window.removeEventListener(name, onFormEvent, true)
    window.removeEventListener('cancel', onDialogCancel, true)
  })
  return { decide, undecide }
}
