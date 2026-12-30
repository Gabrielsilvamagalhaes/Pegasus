import type { InjectionKey } from 'vue'
import { type GlassLook, glassMotions, glassWallpapers } from '../../types/glass/glassLook'
import { readStoredObject } from '../window/storedObject'

/** The glass of someone who never changed it. */
export const defaultGlassLook: GlassLook = {
  tint: 35,
  bend: 60,
  motion: 'fluid',
  wallpaper: 'tide',
  drifts: true,
}

/** Where the look of the glass is kept between runs. */
export interface GlassLookStorage {
  /** The default stands in for each part that was never saved or cannot be read. */
  load(): GlassLook
  save(look: GlassLook): void
}

const storageKey = 'pegasus.glass'

function percentOf(saved: unknown, standard: number): number {
  const isPercent = typeof saved === 'number' && saved >= 0 && saved <= 100
  return isPercent ? saved : standard
}

/**
 * Keeps the look of the glass in the webview's local storage.
 *
 * @example createLocalGlassLookStorage(window.localStorage)
 */
export function createLocalGlassLookStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): GlassLookStorage {
  return {
    load: () => {
      const { tint, bend, motion, wallpaper, drifts } = readStoredObject(storage, storageKey)
      const standard = defaultGlassLook
      return {
        tint: percentOf(tint, standard.tint),
        bend: percentOf(bend, standard.bend),
        motion: glassMotions.find((known) => known === motion) ?? standard.motion,
        wallpaper: glassWallpapers.find((known) => known === wallpaper) ?? standard.wallpaper,
        drifts: typeof drifts === 'boolean' ? drifts : standard.drifts,
      }
    },
    save: (look) => storage.setItem(storageKey, JSON.stringify(look)),
  }
}

/**
 * Injects the storage of the look of the glass.
 *
 * @example const storage = injectRequired(glassLookStorageKey)
 */
export const glassLookStorageKey: InjectionKey<GlassLookStorage> = Symbol('GlassLookStorage')
