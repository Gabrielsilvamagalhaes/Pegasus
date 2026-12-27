import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { AgentAccessService } from '../../services/agentaccess/agentAccessService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostId } from '../../types/hosts/host'
import type { HostFormSectionContext } from '../hosts/useHostForm'

/** State of the "allow agent" switch in the host form. */
export interface AgentAccessSwitch {
  /** As shown. It reaches the backend when the form is saved. */
  allowed: Ref<boolean>
  /** False until the saved value is known. Saving then leaves it as it is. */
  ready: Ref<boolean>
  /** Why the saved value could not be read. */
  failure: ShallowRef<CallFailure | null>
}

/**
 * Reads the switch of the host being edited, and saves it with the form when
 * the user changed it. A new host (`null`) starts switched off.
 *
 * @example const { allowed } = useAgentAccessSwitch(service, useHostFormSection(), host?.id ?? null)
 */
export function useAgentAccessSwitch(
  service: AgentAccessService,
  form: HostFormSectionContext,
  id: HostId | null,
): AgentAccessSwitch {
  const allowed = ref(false)
  const ready = ref(id === null)
  const failure = shallowRef<CallFailure | null>(null)
  let saved = false

  async function readSaved(host: HostId): Promise<void> {
    try {
      saved = await service.isAllowed(host)
      allowed.value = saved
      ready.value = true
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  form.onSaved(async (host) => {
    const wanted = allowed.value
    if (!ready.value || wanted === saved) return
    await service.setAllowed(host.id, wanted)
    saved = wanted
  })
  if (id !== null) void readSaved(id)
  return { allowed, ready, failure }
}
