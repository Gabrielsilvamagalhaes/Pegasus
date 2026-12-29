import { type Ref, ref } from 'vue'
import type { StoredNumber } from '../../services/window/storedNumber'

/** How wide a panel is at first, and how narrow and wide it can get, in pixels. */
export interface PanelWidths {
  readonly usual: number
  readonly narrowest: number
  readonly widest: number
}

/** The width of a panel that the user can drag. */
export interface PanelWidth {
  width: Ref<number>
  load(storage: StoredNumber): void
  /** Takes a new width, within the limits, without remembering it: for a drag. */
  resize(pixels: number): void
  /** Remembers the width it has. */
  keep(storage: StoredNumber): void
}

/**
 * Holds the width of one panel. It is a part of the store of that panel.
 *
 * @example const { width, resize } = createPanelWidth({ usual: 400, narrowest: 320, widest: 760 })
 */
export function createPanelWidth({ usual, narrowest, widest }: PanelWidths): PanelWidth {
  const width = ref(usual)
  const resize = (pixels: number) => {
    width.value = Math.round(Math.min(widest, Math.max(narrowest, pixels)))
  }
  return {
    width,
    resize,
    load: (storage) => resize(storage.load() ?? usual),
    keep: (storage) => storage.save(width.value),
  }
}
