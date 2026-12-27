import { type Ref, ref, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostKeyService } from '../../services/hostkey/hostKeyService'
import type { HostKeyEndpoint, HostKeyIdentity } from '../../types/hostkey/hostKey'

/** The code of an entry that blocks connections and can only be forgotten. */
const unreadableCode = 'hostkey.unreadable'

/** The key stored for an endpoint and the action that forgets it. */
export interface StoredHostKeyState {
  /** Null when there is none, undefined while it is not known. */
  stored: ShallowRef<HostKeyIdentity | null | undefined>
  /** Whether something is stored that is not a key. `stored` is undefined then. */
  unreadable: Ref<boolean>
  busy: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  forget(): Promise<void>
}

/**
 * Follows the key stored for `endpoint`, which may change while it is shown.
 *
 * @example const { stored, forget } = useStoredHostKey(service, () => props.host)
 */
export function useStoredHostKey(
  service: HostKeyService,
  endpoint: () => HostKeyEndpoint,
): StoredHostKeyState {
  const stored = shallowRef<HostKeyIdentity | null | undefined>(undefined)
  const unreadable = ref(false)
  const busy = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  let latest = 0

  /** Drops the outcome when the endpoint changed meanwhile. */
  async function run(work: () => Promise<HostKeyIdentity | null>): Promise<void> {
    latest += 1
    const current = latest
    busy.value = true
    failure.value = null
    try {
      const outcome = await work()
      if (current !== latest) return
      stored.value = outcome
      unreadable.value = false
    } catch (error) {
      if (current !== latest) return
      failure.value = readCallFailure(error)
      // Any other failure, such as one to forget, says nothing about the entry.
      if (failure.value.code === unreadableCode) unreadable.value = true
    } finally {
      if (current === latest) busy.value = false
    }
  }

  async function forgetAt(shown: HostKeyEndpoint): Promise<null> {
    await service.forget(shown)
    return null
  }

  watch(
    () => ({ address: endpoint().address, port: endpoint().port }),
    (shown, previous) => {
      if (previous && shown.address === previous.address && shown.port === previous.port) return
      stored.value = undefined
      unreadable.value = false
      void run(() => service.findStored(shown))
    },
    { immediate: true },
  )

  return { stored, unreadable, busy, failure, forget: () => run(() => forgetAt(endpoint())) }
}
