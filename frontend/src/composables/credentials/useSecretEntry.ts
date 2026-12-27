import { onBeforeUnmount, onMounted, type Ref } from 'vue'
import { type SecretEntry, useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'

/** What the owner of a secret field tells about it. */
export interface SecretEntryControl {
  /** The field still waits for the secret, as after a failed submission. */
  hold(): void
  /** The user gave up. Submitting the form does this by itself. */
  release(): void
}

const watched = ['focusin', 'input', 'pointerdown', 'click', 'submit'] as const

/**
 * Marks `scope` as holding a secret field. Every field for a password or a
 * passphrase uses it, before anything focuses the field: if it closes while the
 * user types, the rest goes nowhere until they acknowledge it. Typing again
 * after a submission counts as typing.
 *
 * @example const { release } = useSecretEntry(form, () => ({ id, name: host.name }))
 */
export function useSecretEntry(
  scope: Readonly<Ref<HTMLElement | null>>,
  entry: () => SecretEntry,
): SecretEntryControl {
  const store = useSecretEntryStore()
  const release = () => store.release(entry().id)
  const hold = () => store.hold(entry())
  function onWindowEvent({ type, target }: Event): void {
    const inside = target instanceof Node && scope.value?.contains(target)
    if (type === 'submit' || (!inside && type !== 'input')) release()
    else if (inside && (type === 'focusin' || type === 'input')) hold()
  }
  onMounted(() => {
    for (const name of watched) window.addEventListener(name, onWindowEvent, true)
  })
  onBeforeUnmount(() => {
    for (const name of watched) window.removeEventListener(name, onWindowEvent, true)
    store.close(entry().id)
  })
  return { hold, release }
}
