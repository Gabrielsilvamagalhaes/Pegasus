import { reactive, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'

/** What Docker did not remove, or not all of it, and the first reason. */
export interface DockerRemovalFailure<T> {
  items: readonly T[]
  failure: CallFailure
}

/** The items that are going because the user asked, and what went wrong. */
export interface DockerRemoval<T> {
  /** Keys of `keyOf`. */
  removing: ReadonlySet<string>
  failed: ShallowRef<DockerRemovalFailure<T> | null>
  /** Removes items at once. Whoever calls it asked the user first. */
  remove(items: readonly T[]): Promise<void>
}

/** What the removal needs from the list. */
export interface DockerRemovalContext<T> {
  /** Tells one item from the others. */
  keyOf(item: T): string
  /** Makes Docker remove the items. */
  run(items: readonly T[]): Promise<void>
  /** Reads the list again. */
  refresh(): Promise<void>
}

/**
 * Removes items of a list of Docker and says how it goes.
 *
 * @example const { remove, removing } = useDockerRemoval({ keyOf: imageKey, run, refresh })
 */
export function useDockerRemoval<T>({
  keyOf,
  run,
  refresh,
}: DockerRemovalContext<T>): DockerRemoval<T> {
  const removing = reactive(new Set<string>())
  const failed: DockerRemoval<T>['failed'] = shallowRef(null)

  async function remove(items: readonly T[]): Promise<void> {
    const wanted = items.filter((item) => !removing.has(keyOf(item)))
    if (!wanted.length) return
    for (const item of wanted) removing.add(keyOf(item))
    failed.value = null
    try {
      await run(wanted)
    } catch (error) {
      failed.value = { items: wanted, failure: readCallFailure(error) }
    }
    // Also after a failure: Docker may have removed the others.
    await refresh()
    for (const item of wanted) removing.delete(keyOf(item))
  }

  return { removing, failed, remove }
}
