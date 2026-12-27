import { defineStore } from 'pinia'
import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'

/** A field where the user types a secret. It never holds what was typed. */
export interface SecretEntry {
  id: string
  /** Whose secret it is: the name of the host, or empty. */
  name: string
}

/** The secret field the keyboard belongs to. */
export interface SecretEntryStore {
  /**
   * The field being typed in. It outlives the field: while it is set nothing
   * else may take the focus, or the rest of the secret would go there.
   */
  held: ShallowRef<(SecretEntry & { closed: boolean }) | null>
  /** The field that closed under the user's hands, until they acknowledge it. */
  interrupted: ComputedRef<SecretEntry | null>
  hold(entry: SecretEntry): void
  /** The user is done with the field: they submitted, or pointed elsewhere. */
  release(id: string): void
  /** The field is gone. It counts as interrupted only if it is still held. */
  close(id: string): void
  acknowledge(): void
}

/**
 * Keeps the rest of a secret from reaching a terminal or another question when
 * its field closes while the user is typing (issue #5).
 *
 * @example const entry = useSecretEntryStore(); tabs.covered = entry.held !== null
 */
export const useSecretEntryStore = defineStore('secretEntry', (): SecretEntryStore => {
  const held: SecretEntryStore['held'] = shallowRef(null)
  return {
    held,
    interrupted: computed(() => (held.value?.closed ? held.value : null)),
    hold: (entry) => {
      held.value = { ...entry, closed: false }
    },
    release: (id) => {
      if (held.value?.id === id && !held.value.closed) held.value = null
    },
    close: (id) => {
      if (held.value?.id === id) held.value = { ...held.value, closed: true }
    },
    acknowledge: () => {
      held.value = null
    },
  }
})
