import { defineStore } from 'pinia'
import {
  type ComputedRef,
  computed,
  type Ref,
  readonly,
  ref,
  type ShallowRef,
  shallowRef,
} from 'vue'

/** A field where the user types a secret. It never holds what was typed. */
export interface SecretEntry {
  id: string
  /** Whose secret it is: the name of the host, or empty. */
  name: string
}

/** What the keyboard of the window may reach because of a secret. */
export interface SecretEntryStore {
  /**
   * The secret the keyboard belongs to: a dialog that is open, or one that left
   * without an answer. While it is set no terminal and no other field gets keys.
   */
  held: ComputedRef<SecretEntry | null>
  /** The dialog that left without an answer, until the user picks something. */
  interrupted: Readonly<Ref<SecretEntry | null>>
  /** When a key was last pressed, in milliseconds, wherever it went. */
  lastKeyAt: Readonly<Ref<number>>
  open(entry: SecretEntry): void
  /** The entry left by the decision of the user. */
  close(id: string): void
  /** The entry left by itself. */
  interrupt(entry: SecretEntry): void
  acknowledge(): void
  noteKey(): void
  /** Pointing at something ends the typing: the next key is a new decision. */
  notePointer(): void
}

type TypingState = Pick<SecretEntryStore, 'lastKeyAt' | 'noteKey' | 'notePointer'>

function useLastKey(): TypingState {
  const lastKeyAt = ref(Number.NEGATIVE_INFINITY)
  return {
    lastKeyAt: readonly(lastKeyAt),
    noteKey: () => {
      lastKeyAt.value = Date.now()
    },
    notePointer: () => {
      lastKeyAt.value = Number.NEGATIVE_INFINITY
    },
  }
}

type EntryState = Omit<SecretEntryStore, keyof TypingState>

function useEntries(): EntryState {
  const opened: ShallowRef<SecretEntry[]> = shallowRef([])
  const interrupted = shallowRef<SecretEntry | null>(null)
  const close = (id: string) => {
    opened.value = opened.value.filter((entry) => entry.id !== id)
  }
  return {
    held: computed(() => interrupted.value ?? opened.value[0] ?? null),
    interrupted: readonly(interrupted),
    open: (entry) => {
      opened.value = [...opened.value, entry]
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
 * @example const entries = useSecretEntryStore(); tabs.covered = entries.held !== null
 */
export const useSecretEntryStore = defineStore(
  'secretEntry',
  (): SecretEntryStore => ({ ...useLastKey(), ...useEntries() }),
)
