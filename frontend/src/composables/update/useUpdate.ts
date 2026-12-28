import { onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { UpdateService } from '../../services/update/updateService'
import type { UpdateState } from '../../types/update/update'

/** The updates of Pegasus as the window shows them. */
export interface Update {
  /** Null until the backend answered. */
  state: Readonly<ShallowRef<UpdateState | null>>
  /** Why the last thing the user pressed failed, or null. */
  failure: Readonly<ShallowRef<CallFailure | null>>
  /** Reads the state again, for what changes without an event: the sessions. */
  refresh(): Promise<void>
  check(): Promise<void>
  install(): Promise<void>
  cancelDownload(): Promise<void>
  setAutomatic(automatic: boolean): Promise<void>
  /** Restarts into the new version, ending the sessions that `state` counts. */
  restart(): Promise<void>
}

/**
 * Follows the updates while the scope lives.
 *
 * @example const { state, install } = useUpdate(service)
 */
export function useUpdate(service: UpdateService): Update {
  const state = shallowRef<UpdateState | null>(null)
  const callFailure = shallowRef<CallFailure | null>(null)
  let lastAsked = 0

  /** Answers can overtake each other: only the one to the last question counts. */
  async function refresh(): Promise<void> {
    lastAsked += 1
    const asked = lastAsked
    try {
      const read = await service.state()
      if (asked === lastAsked) state.value = read
    } catch (error) {
      console.info(JSON.stringify({ event: 'update_state_unread', reason: String(error) }))
    }
  }

  async function attempt(call: () => Promise<void>): Promise<void> {
    callFailure.value = null
    try {
      await call()
    } catch (error) {
      callFailure.value = readCallFailure(error)
    }
    await refresh()
  }

  onScopeDispose(service.onChanged(() => void refresh()))
  void refresh()
  return {
    state,
    failure: callFailure,
    refresh,
    check: () => attempt(() => service.check()),
    install: () => attempt(() => service.install()),
    cancelDownload: () => attempt(() => service.cancelDownload()),
    setAutomatic: (automatic) => attempt(() => service.setAutomatic(automatic)),
    restart: () => attempt(() => service.restart(state.value?.activeSessions ?? 0)),
  }
}
