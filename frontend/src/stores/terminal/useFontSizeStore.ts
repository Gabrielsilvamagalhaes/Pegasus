import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import { defaultFontSize, type FontSizeStorage } from '../../services/terminal/fontSizeStorage'

/** The smallest and largest font size of a terminal, in pixels. */
export const fontSizeLimits = { smallest: 8, largest: 32 } as const

/** The font size every terminal is drawn with. */
export interface FontSizeState {
  size: Ref<number>
  load(storage: FontSizeStorage): void
  /** Grows or shrinks by `step` pixels, within the limits, and remembers it. */
  change(storage: FontSizeStorage, step: number): void
  reset(storage: FontSizeStorage): void
}

function withinLimits(pixels: number): number {
  return Math.min(fontSizeLimits.largest, Math.max(fontSizeLimits.smallest, pixels))
}

/**
 * One font size for every tab.
 *
 * @example const fontSize = useFontSizeStore(); fontSize.change(storage, 1)
 */
export const useFontSizeStore = defineStore('terminalFontSize', (): FontSizeState => {
  const size = ref(defaultFontSize)

  function apply(storage: FontSizeStorage, pixels: number): void {
    size.value = withinLimits(pixels)
    storage.save(size.value)
  }

  return {
    size,
    load: (storage) => {
      size.value = withinLimits(storage.load() ?? defaultFontSize)
    },
    change: (storage, step) => apply(storage, size.value + step),
    reset: (storage) => apply(storage, defaultFontSize),
  }
})
