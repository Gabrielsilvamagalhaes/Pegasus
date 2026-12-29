import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { EditorShareStorage } from '../../services/window/editorShareStorage'

/** How much of the height the editor takes from the terminal, in percent. */
export const editorShares = { usual: 60, least: 20, most: 85 } as const

/** The height of the editor above the terminal, the same in every tab. */
export interface EditorShareStore {
  share: Ref<number>
  load(storage: EditorShareStorage): void
  /** Takes a new share, within the limits, without remembering it: for a drag. */
  resize(percent: number): void
  /** Remembers the share it has. */
  keep(storage: EditorShareStorage): void
}

/**
 * How the editor and the terminal share the height. A share, unlike a number of pixels,
 * fits a window of any height.
 *
 * @example const split = useEditorShareStore(); split.resize(50)
 */
export const useEditorShareStore = defineStore('editorShare', (): EditorShareStore => {
  const share = ref<number>(editorShares.usual)
  const resize = (percent: number) => {
    share.value = Math.min(editorShares.most, Math.max(editorShares.least, percent))
  }
  return {
    share,
    resize,
    load: (storage) => resize(storage.load() ?? editorShares.usual),
    keep: (storage) => storage.save(Math.round(share.value)),
  }
})
