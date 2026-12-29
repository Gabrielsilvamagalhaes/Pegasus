import type { InjectionKey } from 'vue'
import { createStoredNumber, type StoredNumber } from './storedNumber'

/** Where the width of the Docker panel, in pixels, is kept between runs. */
export type DockerWidthStorage = StoredNumber

/**
 * Keeps the width of the Docker panel in the webview's local storage.
 *
 * @example createLocalDockerWidthStorage(window.localStorage)
 */
export function createLocalDockerWidthStorage(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): DockerWidthStorage {
  return createStoredNumber(storage, 'pegasus.docker.width')
}

/**
 * Injects the storage of the width of the Docker panel.
 *
 * @example const storage = inject(dockerWidthStorageKey, null)
 */
export const dockerWidthStorageKey: InjectionKey<DockerWidthStorage> = Symbol('DockerWidthStorage')
