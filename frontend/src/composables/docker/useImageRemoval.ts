import { reactive, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DockerService } from '../../services/docker/dockerService'
import type { DockerImage } from '../../types/docker/docker'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import { imageKey } from './imageNames'

/** Images that Docker did not remove, or not all of them, and the first reason. */
export interface ImageRemovalFailure {
  images: readonly DockerImage[]
  failure: CallFailure
}

/** The images that are going because the user asked, and what went wrong. */
export interface ImageRemoval {
  /** Keys of `imageKey`. */
  removing: ReadonlySet<string>
  failed: ShallowRef<ImageRemovalFailure | null>
  /** Removes images at once. Whoever calls it asked the user first. */
  remove(images: readonly DockerImage[]): Promise<void>
}

/** What the removal needs from the list. */
export interface ImageRemovalContext {
  sessionId(): TerminalSessionId
  /** Reads the images again. */
  refresh(): Promise<void>
}

/**
 * Removes images and says how it goes.
 *
 * @example const { remove, removing } = useImageRemoval(service, { sessionId, refresh })
 */
export function useImageRemoval(
  service: DockerService,
  { sessionId, refresh }: ImageRemovalContext,
): ImageRemoval {
  const removing = reactive(new Set<string>())
  const failed = shallowRef<ImageRemovalFailure | null>(null)

  async function remove(images: readonly DockerImage[]): Promise<void> {
    const wanted = images.filter((image) => !removing.has(imageKey(image)))
    if (!wanted.length) return
    for (const image of wanted) removing.add(imageKey(image))
    failed.value = null
    try {
      await service.removeImages(sessionId(), wanted)
    } catch (error) {
      failed.value = { images: wanted, failure: readCallFailure(error) }
    }
    // Also after a failure: Docker may have removed the others.
    await refresh()
    for (const image of wanted) removing.delete(imageKey(image))
  }

  return { removing, failed, remove }
}
