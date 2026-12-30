import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { defaultFont, type FontStorage } from '../../services/fonts/fontStorage'
import type { ChosenFont, FontFamily } from '../../types/fonts/font'

/** The font that the user chose, and the one that is drawn. */
export interface FontStore {
  chosen: ShallowRef<ChosenFont>
  /**
   * Follows `chosen` once the letters are loaded. A terminal measures a letter when it
   * changes its font, so before that it would take the size of another font.
   */
  drawn: Ref<FontFamily>
  load(storage: FontStorage): void
  change(storage: FontStorage, wanted: Partial<ChosenFont>): void
}

/**
 * One font for every terminal, file and command.
 *
 * @example useFontStore().change(storage, { family: 'Fira Code' })
 */
export const useFontStore = defineStore('font', (): FontStore => {
  const chosen = shallowRef<ChosenFont>(defaultFont)
  const drawn = ref<FontFamily>(defaultFont.family)
  return {
    chosen,
    drawn,
    load: (storage) => {
      chosen.value = storage.load()
    },
    change: (storage, wanted) => {
      chosen.value = { ...chosen.value, ...wanted }
      storage.save(chosen.value)
    },
  }
})
