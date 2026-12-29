import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { FileIconSet, LoadFileIconSet } from '../../services/files/icons/fileIconSet'
import type { FileIconStorage } from '../../services/files/icons/fileIconStorage'
import type { FileIconStyle } from '../../types/files/fileIcon'

/** Which icons the files have, and the icons themselves once they were needed. */
export interface FileIconStore {
  style: Ref<FileIconStyle>
  /** Null until the icons are here: line icons stand in for them. */
  set: ShallowRef<FileIconSet | null>
  load(storage: FileIconStorage): void
  choose(storage: FileIconStorage, style: FileIconStyle): void
  /** Loads the icons in color, once. A failure is logged, and the next call tries again. */
  need(loadSet: LoadFileIconSet): Promise<void>
}

/**
 * One choice of icons for every tree and editor.
 *
 * @example useFileIconStore().choose(storage, 'simple')
 */
export const useFileIconStore = defineStore('fileIcons', (): FileIconStore => {
  const style = ref<FileIconStyle>('simple')
  const set = shallowRef<FileIconSet | null>(null)
  let loading: Promise<void> | null = null

  async function read(loadSet: LoadFileIconSet): Promise<void> {
    try {
      set.value = await loadSet()
    } catch (error) {
      loading = null
      console.info(JSON.stringify({ event: 'file_icons_failed', reason: String(error) }))
    }
  }

  return {
    style,
    set,
    load: (storage) => {
      style.value = storage.load()
    },
    choose: (storage, wanted) => {
      style.value = wanted
      storage.save(wanted)
    },
    need: (loadSet) => {
      loading ??= read(loadSet)
      return loading
    },
  }
})
