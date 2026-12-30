import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { defaultGlassLook, type GlassLookStorage } from '../../services/glass/glassLookStorage'
import type { GlassEffort, GlassLook } from '../../types/glass/glassLook'

/** How the glass looks, and how much of it this computer draws. */
export interface GlassLookStore {
  look: ShallowRef<GlassLook>
  /** Set by what draws the glass. */
  effort: Ref<GlassEffort>
  load(storage: GlassLookStorage): void
  change(storage: GlassLookStorage, wanted: Partial<GlassLook>): void
}

/**
 * One look for every theme of glass.
 *
 * @example useGlassLookStore().change(storage, { wallpaper: 'dusk' })
 */
export const useGlassLookStore = defineStore('glassLook', (): GlassLookStore => {
  const look = shallowRef<GlassLook>(defaultGlassLook)
  return {
    look,
    effort: ref<GlassEffort>('full'),
    load: (storage) => {
      look.value = storage.load()
    },
    change: (storage, wanted) => {
      look.value = { ...look.value, ...wanted }
      storage.save(look.value)
    },
  }
})
