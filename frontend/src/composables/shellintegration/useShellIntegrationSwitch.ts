import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ShellIntegrationService } from '../../services/shellintegration/shellIntegrationService'
import type { HostId } from '../../types/hosts/host'

/** State of the shell integration switch in the settings of a host. */
export interface ShellIntegrationSwitch {
  /** What is saved. */
  isOn: Ref<boolean>
  /** False until the saved value is known, and while a change is being saved. */
  ready: Ref<boolean>
  /** Why the value could not be read or saved. */
  failure: ShallowRef<CallFailure | null>
  change(isOn: boolean): Promise<void>
}

/**
 * Reads the switch of a saved host and saves every change at once.
 *
 * @example const { isOn, change } = useShellIntegrationSwitch(service, host.id)
 */
export function useShellIntegrationSwitch(
  service: ShellIntegrationService,
  id: HostId,
): ShellIntegrationSwitch {
  const isOn = ref(true)
  const ready = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  async function settle(call: () => Promise<boolean>): Promise<void> {
    ready.value = false
    failure.value = null
    try {
      isOn.value = await call()
      ready.value = true
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  async function change(wanted: boolean): Promise<void> {
    await settle(async () => {
      await service.setOn(id, wanted)
      return wanted
    })
    // Still what was saved before, which the user may change again.
    ready.value = true
  }
  void settle(() => service.isOn(id))
  return { isOn, ready, failure, change }
}
