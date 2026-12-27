import { type Ref, ref, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostKeyService } from '../../services/hostkey/hostKeyService'
import type { HostKeyEndpoint, HostKeyIdentity } from '../../types/hostkey/hostKey'

/** The key stored for an endpoint and the action that forgets it. */
export interface StoredHostKeyState {
  /** Null when there is none, undefined while it is not known. */
  stored: ShallowRef<HostKeyIdentity | null | undefined>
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
      if (current === latest) stored.value = outcome
    } catch (error) {
      if (current === latest) failure.value = readCallFailure(error)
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
      void run(() => service.findStored(shown))
    },
    { immediate: true },
  )

  return { stored, busy, failure, forget: () => run(() => forgetAt(endpoint())) }
}
