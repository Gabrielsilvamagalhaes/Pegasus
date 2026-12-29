import type { LoadFileIconSet } from './fileIconSet'

/**
 * Loads Material Icon Theme when the files of a server first show: it is over a megabyte.
 *
 * @example app.provide(fileIconSetKey, loadMaterialIcons)
 */
export const loadMaterialIcons: LoadFileIconSet = async () =>
  (await import('./materialIcons')).materialIcons
