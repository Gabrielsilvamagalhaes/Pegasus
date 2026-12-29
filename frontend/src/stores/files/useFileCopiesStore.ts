import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { FileCopy } from '../../types/files/files'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** The uploads and downloads that are on screen. */
export interface FileCopiesStore {
  copies: Ref<FileCopy[]>
  copiesOf(id: TerminalSessionId): FileCopy[]
  /** Takes the news about a copy. Its first news take away those that are done. */
  note(copy: FileCopy): void
  dismiss(copyId: string): void
}

/**
 * The copies between this computer and the servers.
 *
 * @example service.onCopyChanged(useFileCopiesStore().note)
 */
export const useFileCopiesStore = defineStore('fileCopies', (): FileCopiesStore => {
  const copies = ref<FileCopy[]>([])
  return {
    copies,
    copiesOf: (id) => copies.value.filter((copy) => copy.sessionId === id),
    note: (copy) => {
      const known = copies.value.findIndex(({ id }) => id === copy.id)
      if (known >= 0) copies.value[known] = copy
      else copies.value = [...copies.value.filter(({ state }) => state !== 'done'), copy]
    },
    dismiss: (copyId) => {
      copies.value = copies.value.filter(({ id }) => id !== copyId)
    },
  }
})
