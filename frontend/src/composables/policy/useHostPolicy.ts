import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { PolicyService } from '../../services/policy/policyService'
import type { HostId } from '../../types/hosts/host'
import type { PolicyLevel, SavedHostPolicy } from '../../types/policy/hostPolicy'

/** State of the agent policy in the settings of a host. */
export interface HostPolicyState {
  /** What is saved, null until it is known. */
  saved: ShallowRef<SavedHostPolicy | null>
  /** The allowlist as typed, one entry per line. */
  typed: Ref<string>
  /** False until the policy is known, and while a call is in progress. */
  ready: Ref<boolean>
  /** Why the last call failed. */
  failure: ShallowRef<CallFailure | null>
  /** Saves the level and leaves what was typed alone. */
  chooseLevel(level: PolicyLevel): Promise<void>
  saveAllowlist(): Promise<void>
  /** Saves the list that ships with the application. */
  restoreAllowlist(): Promise<void>
}

/**
 * Reads the policy of a saved host and saves every change at once.
 *
 * @example const { saved, chooseLevel } = useHostPolicy(service, host.id)
 */
export function useHostPolicy(service: PolicyService, id: HostId): HostPolicyState {
  const saved = shallowRef<SavedHostPolicy | null>(null)
  const typed = ref('')
  const ready = ref(false)
  const failure = shallowRef<CallFailure | null>(null)

  async function settle(call: () => Promise<void>): Promise<void> {
    ready.value = false
    failure.value = null
    try {
      await call()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
    // A policy that was never read cannot be changed.
    ready.value = saved.value !== null
  }
  function show(policy: SavedHostPolicy): void {
    saved.value = policy
    typed.value = policy.allowlist.join('\n')
  }
  async function saveEntries(allowlist: string[]): Promise<void> {
    if (saved.value) show(await service.save(id, { level: saved.value.level, allowlist }))
  }

  void settle(async () => show(await service.read(id)))
  return {
    saved,
    typed,
    ready,
    failure,
    chooseLevel: (level) =>
      settle(async () => {
        const allowlist = saved.value?.allowlist ?? []
        saved.value = await service.save(id, { level, allowlist })
      }),
    saveAllowlist: () => settle(() => saveEntries(typed.value.split('\n'))),
    restoreAllowlist: () => settle(async () => saveEntries(await service.defaultAllowlist())),
  }
}
