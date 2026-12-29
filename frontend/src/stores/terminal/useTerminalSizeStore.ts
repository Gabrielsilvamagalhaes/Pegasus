import { defineStore } from 'pinia'
import { type Ref, shallowRef } from 'vue'
import { initialTerminalSize } from '../../types/terminal/initialSize'
import type { TerminalSize } from '../../types/terminal/terminal'

/** How large the terminals of the window are. */
export interface TerminalSizeStore {
  /** The size a terminal had last. All of them have the same place in the window. */
  latest: Ref<Readonly<TerminalSize>>
  note(size: TerminalSize): void
}

/**
 * The size for a program that must start with the right one: "docker exec" misses a
 * change that comes while it starts.
 *
 * @example service.open(id, program, container, useTerminalSizeStore().latest)
 */
export const useTerminalSizeStore = defineStore('terminalSize', (): TerminalSizeStore => {
  const latest = shallowRef<Readonly<TerminalSize>>(initialTerminalSize)
  return {
    latest,
    note: (size) => {
      latest.value = size
    },
  }
})
