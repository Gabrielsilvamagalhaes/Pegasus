import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { PolicyService } from '../../services/policy/policyService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useAskingLevelStore } from '../../stores/policy/useAskingLevelStore'
import type { HostId } from '../../types/hosts/host'
import type { PolicyLevel, SavedHostPolicy } from '../../types/policy/hostPolicy'

/** Whether the agent waits for approvals on a host. */
export type AgentMode = 'asking' | 'automatic'

export interface HostAgentMode {
  /** Null until it is known, and without a host. */
  mode: ComputedRef<AgentMode | null>
  canBeAutomatic: ComputedRef<boolean>
  isSaving: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  /** Saves the mode of `id` at once. The allowlist stays as it is. */
  change(id: HostId, wanted: AgentMode): Promise<void>
}

/**
 * The mode of the agent on the host with this ID, for a switch outside the settings of the
 * host. It is read again when the editor of the hosts closes, which may have changed it.
 *
 * @example const { mode, change } = useHostAgentMode(service, hostId)
 */
export function useHostAgentMode(
  service: PolicyService,
  hostId: Readonly<Ref<HostId | null>>,
): HostAgentMode {
  const hosts = useHostStore()
  const asking = useAskingLevelStore()
  const saved = shallowRef<SavedHostPolicy | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  const isSaving = ref(false)
  let turn = 0

  /** Shows what the call brings, unless another host or a newer call came meanwhile. */
  async function show(id: HostId, call: () => Promise<SavedHostPolicy>): Promise<void> {
    // A call for another host must not discard what is being read for this one.
    if (id === hostId.value) turn++
    const mine = turn
    const isCurrent = () => mine === turn && id === hostId.value
    failure.value = null
    try {
      const policy = await call()
      asking.note(id, policy.level)
      if (isCurrent()) saved.value = policy
    } catch (error) {
      if (isCurrent()) failure.value = readCallFailure(error)
    }
  }
  function read(): void {
    if (hostId.value) void show(hostId.value, () => service.read(hostId.value ?? ''))
  }
  async function write(id: HostId, wanted: AgentMode): Promise<SavedHostPolicy> {
    const stored = await service.read(id)
    asking.note(id, stored.level)
    const level: PolicyLevel = wanted === 'automatic' ? wanted : asking.levelOf(id)
    return service.save(id, { level, allowlist: stored.allowlist })
  }

  watch(
    hostId,
    () => {
      saved.value = null
      failure.value = null
      read()
    },
    { immediate: true },
  )
  watch(
    () => hosts.editing,
    (editing) => editing || read(),
  )

  return {
    mode: computed(() => {
      if (!saved.value) return null
      return saved.value.level === 'automatic' && saved.value.canBeAutomatic
        ? 'automatic'
        : 'asking'
    }),
    canBeAutomatic: computed(() => saved.value?.canBeAutomatic ?? false),
    isSaving,
    failure,
    async change(id, wanted) {
      if (isSaving.value) return
      isSaving.value = true
      await show(id, () => write(id, wanted))
      isSaving.value = false
    },
  }
}
