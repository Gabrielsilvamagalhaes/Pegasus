import { type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TrayService } from '../../services/tray/trayService'
import type { TrayState } from '../../types/tray/trayState'

/** What closing the window does, as the settings show it. */
export interface WindowClosingSetting {
  /** What is saved, null until it is known. */
  state: ShallowRef<TrayState | null>
  /** Why it could not be read or saved. */
  failure: ShallowRef<CallFailure | null>
  choose(keepsRunning: boolean): Promise<void>
}

/**
 * Reads what closing the window does, and saves a change at once.
 *
 * @example const { state, choose } = useWindowClosing(service)
 */
export function useWindowClosing(service: TrayService): WindowClosingSetting {
  const state = shallowRef<TrayState | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  async function settle(call: () => Promise<void>): Promise<void> {
    failure.value = null
    try {
      await call()
      state.value = await service.state()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  void settle(async () => {})
  return { state, failure, choose: (wanted) => settle(() => service.setKeepsRunning(wanted)) }
}
