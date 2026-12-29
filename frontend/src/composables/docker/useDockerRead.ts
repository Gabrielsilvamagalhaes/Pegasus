import {
  onScopeDispose,
  type Ref,
  ref,
  type ShallowRef,
  shallowRef,
  type WatchSource,
  watch,
} from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'

/** What was read last and how the reading goes. */
export interface DockerRead<T> {
  value: ShallowRef<T | null>
  /** Why the last reading failed. */
  failure: ShallowRef<CallFailure | null>
  isReading: Ref<boolean>
  /** Reads again. The value stays until the answer. */
  read(): Promise<void>
}

/**
 * Reads something of Docker now and each time one of `sources` changes. Only the answer
 * to the last question counts.
 *
 * @example const { value } = useDockerRead(() => service.images(id), [() => props.refreshes])
 */
export function useDockerRead<T>(
  ask: () => Promise<T>,
  sources: WatchSource<unknown>[],
): DockerRead<T> {
  const value = shallowRef<T | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  const isReading = ref(false)
  let latest = 0

  async function read(): Promise<void> {
    latest += 1
    const asked = latest
    isReading.value = true
    const settle = (found: T | null, why: CallFailure | null) => {
      if (asked !== latest) return
      if (found !== null) value.value = found
      failure.value = why
      isReading.value = false
    }
    try {
      settle(await ask(), null)
    } catch (error) {
      settle(null, readCallFailure(error))
    }
  }

  watch(sources, read, { immediate: true })
  onScopeDispose(() => {
    latest += 1
  })
  return { value, failure, isReading, read }
}
