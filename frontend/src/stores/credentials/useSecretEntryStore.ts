import { defineStore } from 'pinia'
import { type ComputedRef, computed, type Ref, readonly, type ShallowRef, shallowRef } from 'vue'

/** A field where the user types a secret. It never holds what was typed. */
export interface SecretEntry {
  id: string
  /** Whose secret it is: the name of the host, or empty. */
  name: string
}

/** Where a dialog is: over the whole workspace, or in the layer of one tab. */
export type SecretPlace = 'window' | 'tab'

/** What the keyboard of the window may reach because of a secret. */
export interface SecretEntryStore {
  /**
   * The secret the keyboard belongs to: a dialog that is open, or one that left
   * without an answer. While it is set no terminal and no other field gets keys.
   */
  held: ComputedRef<SecretEntry | null>
  /** The dialog that left without an answer, until the user picks something. */
  interrupted: Readonly<Ref<SecretEntry | null>>
  /**
   * Whether the terminals must be covered. A dialog inside a tab does not: it
   * would be covered with them. There the guard alone keeps the keys away.
   */
  covers: ComputedRef<boolean>
  open(entry: SecretEntry, place: SecretPlace): void
  /** The entry left by the decision of the user. */
  close(id: string): void
  /** The entry left by itself. */
  interrupt(entry: SecretEntry): void
  acknowledge(): void
}

type OpenedEntry = SecretEntry & { place: SecretPlace }

function useEntries(): SecretEntryStore {
  const opened: ShallowRef<OpenedEntry[]> = shallowRef([])
  const interrupted = shallowRef<SecretEntry | null>(null)
  const isOverWorkspace = () => opened.value.some(({ place }) => place === 'window')
  const close = (id: string) => {
    opened.value = opened.value.filter((entry) => entry.id !== id)
  }
  return {
    held: computed(() => interrupted.value ?? opened.value[0] ?? null),
    covers: computed(() => interrupted.value !== null || isOverWorkspace()),
    interrupted: readonly(interrupted),
    open: (entry, place) => {
      opened.value = [...opened.value, { ...entry, place }]
    },
    close,
    interrupt: (entry) => {
      close(entry.id)
      interrupted.value ??= entry
    },
    acknowledge: () => {
      interrupted.value = null
    },
  }
}

/**
 * Who owns the keyboard while a secret is asked for. `useSecretDeparture`
 * writes it and `useSecretKeyboardGuard` enforces it (issue #5).
 *
 * @example const entries = useSecretEntryStore(); tabs.covered = entries.covers
 */
export const useSecretEntryStore = defineStore('secretEntry', useEntries)
