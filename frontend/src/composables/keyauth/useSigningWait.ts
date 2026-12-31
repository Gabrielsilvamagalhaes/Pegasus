import { onScopeDispose, type Ref, ref } from 'vue'
import type { UserAgentService } from '../../services/keyauth/userAgentService'

/** Whether a connection waits for ssh-agent, and how to stop it. */
export interface SigningWait {
  waiting: Ref<boolean>
  cancel(): Promise<void>
}

/**
 * Follows the signatures that ssh-agent takes long to give.
 *
 * @example const { waiting, cancel } = useSigningWait(service)
 */
export function useSigningWait(service: UserAgentService): SigningWait {
  const waiting = ref(false)
  onScopeDispose(
    service.onSigning((isWaiting) => {
      waiting.value = isWaiting
    }),
  )
  return { waiting, cancel: () => service.cancelSigning() }
}
