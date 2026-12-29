import type { InjectionKey } from 'vue'
import type { FileIconSubject } from '../../../types/files/fileIcon'

/** The icons in color for files and folders. */
export interface FileIconSet {
  /** The address of the image for an entry, made for a light or a dark ground. */
  addressOf(subject: FileIconSubject, isOnLight: boolean): string
}

/** Loads the icons when the first of them shows. */
export type LoadFileIconSet = () => Promise<FileIconSet>

/**
 * Injects the loader of the icons.
 *
 * @example const load = inject(fileIconSetKey, null)
 */
export const fileIconSetKey: InjectionKey<LoadFileIconSet> = Symbol('FileIconSet')
