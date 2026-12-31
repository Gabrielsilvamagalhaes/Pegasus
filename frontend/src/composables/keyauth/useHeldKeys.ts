import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { UserAgentService } from '../../services/keyauth/userAgentService'
import type { HeldKey } from '../../types/keyauth/sshKey'

/** What ssh-agent holds, as last read. */
export interface HeldKeyList {
  /** Null until ssh-agent answered. */
  keys: ShallowRef<HeldKey[] | null>
  failure: ShallowRef<CallFailure | null>
  reading: Ref<boolean>
  read(): Promise<void>
}

/**
 * Reads the keys of ssh-agent, now and whenever `read` is called.
 *
 * @example const { keys, read } = useHeldKeys(service)
 */
export function useHeldKeys(service: UserAgentService): HeldKeyList {
  const keys = shallowRef<HeldKey[] | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  const reading = ref(false)

  async function read(): Promise<void> {
    if (reading.value) return
    reading.value = true
    try {
      keys.value = await service.heldKeys()
      failure.value = null
    } catch (error) {
      keys.value = null
      failure.value = readCallFailure(error)
    } finally {
      reading.value = false
    }
  }

  void read()
  return { keys, failure, reading, read }
}
