import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { PolicyService } from '../../services/policy/policyService'
import type { HostId } from '../../types/hosts/host'
import type { PolicyLevel, SavedHostPolicy } from '../../types/policy/hostPolicy'
import type { HostFormSectionContext } from '../hosts/useHostForm'
import { editedAllowlist } from './allowlistEdit'

/** State of the agent policy in the form of a host. It is saved with the form. */
export interface HostPolicyState {
  /** What is saved, null until it is known. */
  saved: ShallowRef<SavedHostPolicy | null>
  /** The level as chosen. */
  level: Ref<PolicyLevel>
  /** The allowlist as typed, one entry per line. */
  typed: Ref<string>
  /** False until the policy is known. Saving the form then leaves it as it is. */
  ready: ComputedRef<boolean>
  /** Why the last call failed. */
  failure: ShallowRef<CallFailure | null>
  /** Reads what is saved again, and keeps what the user changed. */
  refresh(): Promise<void>
  /** Puts the list that ships with the application in the field. */
  restoreAllowlist(): Promise<void>
}

/** Resolves once the call settled, with its failure in `failure`. */
function useFailureNote(failure: ShallowRef<CallFailure | null>) {
  return async (call: () => Promise<void>): Promise<void> => {
    failure.value = null
    try {
      await call()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
}

/** The policy as the user edits it, beside the one they were shown. */
function useEditedPolicy() {
  const saved = shallowRef<SavedHostPolicy | null>(null)
  const level = ref<PolicyLevel>('approve_all')
  const typed = ref('')
  const shownList = () => (saved.value?.allowlist ?? []).join('\n')
  const isLevelEdited = () => saved.value !== null && level.value !== saved.value.level
  const isListEdited = () => saved.value !== null && typed.value !== shownList()
  function show(policy: SavedHostPolicy): void {
    const keepsLevel = isLevelEdited()
    const keepsList = isListEdited()
    saved.value = policy
    if (!keepsLevel) level.value = policy.level
    if (!keepsList) typed.value = shownList()
  }
  return { saved, level, typed, show, isLevelEdited, isListEdited }
}

/**
 * Reads the policy of a saved host, and saves what the user changed in it with the form.
 *
 * @example const { level, typed } = useHostPolicy(service, useHostFormSection(), host.id)
 */
export function useHostPolicy(
  service: PolicyService,
  form: HostFormSectionContext,
  id: HostId,
): HostPolicyState {
  const failure = shallowRef<CallFailure | null>(null)
  const settle = useFailureNote(failure)
  const { saved, level, typed, show, isLevelEdited, isListEdited } = useEditedPolicy()

  form.onSaved(async (host) => {
    const shown = saved.value
    if (!shown || (!isLevelEdited() && !isListEdited())) return
    // Another login may have cost the host lines, or the automatic level (issue #15).
    const stored = await service.read(host.id)
    const wanted = {
      level: isLevelEdited() ? level.value : stored.level,
      allowlist: isListEdited()
        ? editedAllowlist(stored.allowlist, shown.allowlist, typed.value.split('\n'))
        : stored.allowlist,
    }
    const written = await service.save(host.id, wanted)
    level.value = written.level
    typed.value = written.allowlist.join('\n')
    saved.value = written
  })

  const refresh = () => settle(async () => show(await service.read(id)))
  void refresh()
  return {
    saved,
    level,
    typed,
    ready: computed(() => saved.value !== null),
    failure,
    refresh,
    restoreAllowlist: () =>
      settle(async () => {
        typed.value = (await service.defaultAllowlist()).join('\n')
      }),
  }
}
