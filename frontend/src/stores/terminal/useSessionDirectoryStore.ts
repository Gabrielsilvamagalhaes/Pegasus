import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** Where the shell of each session was at its last prompt. */
export interface SessionDirectoryState {
  directories: Ref<Record<TerminalSessionId, string>>
  /** The whole path, or an empty text when it is not known, as without shell integration. */
  directoryOf(id: TerminalSessionId): string
  note(id: TerminalSessionId, directory: string): void
  forget(id: TerminalSessionId): void
}

/**
 * The directory of each session. The server chooses the text: show it as text only.
 *
 * @example const directory = computed(() => useSessionDirectoryStore().directoryOf(tab.sessionId))
 */
export const useSessionDirectoryStore = defineStore(
  'sessionDirectory',
  (): SessionDirectoryState => {
    const directories = ref<Record<TerminalSessionId, string>>({})
    return {
      directories,
      directoryOf: (id) => directories.value[id] ?? '',
      note: (id, directory) => {
        directories.value[id] = directory
      },
      forget: (id) => {
        delete directories.value[id]
      },
    }
  },
)
