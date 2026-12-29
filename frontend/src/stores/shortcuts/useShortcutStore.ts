import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { defaultShortcuts, shortcutActions } from '../../services/shortcuts/defaultShortcuts'
import { combinationOf, type PressedKeys } from '../../services/shortcuts/keyCombination'
import type { ShortcutStorage } from '../../services/shortcuts/shortcutStorage'
import type {
  KeyCombination,
  ShortcutAction,
  ShortcutBindings,
  ShortcutSlot,
} from '../../types/shortcuts/shortcut'

/** The shortcuts, and what changes them. Every change is remembered at once. */
export interface ShortcutStore {
  bindings: ShallowRef<ShortcutBindings>
  /** Whether the keys are pressed to choose a shortcut, so that none may run. */
  isRecording: Ref<boolean>
  /** The action of a key press, or null when the keys belong to somebody else. */
  actionOf(pressed: PressedKeys): ShortcutAction | null
  isChanged(action: ShortcutAction): boolean
  load(storage: ShortcutStorage): void
  /** Puts a combination in a slot. Whichever action had it loses it. */
  put(storage: ShortcutStorage, slot: ShortcutSlot, combination: KeyCombination): void
  remove(storage: ShortcutStorage, slot: ShortcutSlot): void
  /** Gives an action what it comes with, also from the action that has it now. */
  restore(storage: ShortcutStorage, action: ShortcutAction): void
  restoreAll(storage: ShortcutStorage): void
}

function isAsItComes(bindings: ShortcutBindings, action: ShortcutAction): boolean {
  return bindings[action].join() === defaultShortcuts[action].join()
}

function changedOf(bindings: ShortcutBindings): Partial<ShortcutBindings> {
  const changed = shortcutActions.filter((action) => !isAsItComes(bindings, action))
  return Object.fromEntries(changed.map((action) => [action, bindings[action]]))
}

/** Gives `list` to an action and takes it from every other one: keys do one thing. */
function giveTo(
  bindings: ShortcutBindings,
  action: ShortcutAction,
  list: readonly KeyCombination[],
): ShortcutBindings {
  const given = { ...bindings }
  for (const other of shortcutActions) {
    given[other] = bindings[other].filter((combination) => !list.includes(combination))
  }
  given[action] = list
  return given
}

/** What the user chose goes before a default, also one that a later version brings. */
function withChanges(changed: Partial<ShortcutBindings>): ShortcutBindings {
  return shortcutActions.reduce((bindings, action) => {
    const list = changed[action]
    return list ? giveTo(bindings, action, list) : bindings
  }, defaultShortcuts)
}

/**
 * One set of shortcuts for the window, the terminals and the editor.
 *
 * @example if (useShortcutStore().actionOf(keyboardEvent) === 'saveFile') save()
 */
export const useShortcutStore = defineStore('shortcuts', (): ShortcutStore => {
  const bindings = shallowRef(defaultShortcuts)
  function keep(storage: ShortcutStorage, next: ShortcutBindings): void {
    bindings.value = next
    storage.save(changedOf(next))
  }
  return {
    bindings,
    isRecording: ref(false),
    actionOf: (pressed) => {
      const combination = combinationOf(pressed)
      if (!combination) return null
      return shortcutActions.find((one) => bindings.value[one].includes(combination)) ?? null
    },
    isChanged: (action) => !isAsItComes(bindings.value, action),
    load: (storage) => {
      bindings.value = withChanges(storage.load())
    },
    put: (storage, { action, index }, combination) => {
      const list = [...bindings.value[action]]
      list[Math.min(index, list.length)] = combination
      keep(storage, giveTo(bindings.value, action, list))
    },
    remove: (storage, { action, index }) => {
      const list = bindings.value[action].filter((_, place) => place !== index)
      keep(storage, { ...bindings.value, [action]: list })
    },
    restore: (storage, action) =>
      keep(storage, giveTo(bindings.value, action, defaultShortcuts[action])),
    restoreAll: (storage) => keep(storage, defaultShortcuts),
  }
})
