import { defineStore } from 'pinia'
import { markRaw, reactive } from 'vue'
import type { CallFailure } from '../../services/callFailure'
import type { HostId } from '../../types/hosts/host'

/** The connections to saved hosts that the user asked for, one at a time for each host. */
export interface HostAttemptStore {
  isConnecting(id: HostId): boolean
  failureOf(id: HostId): CallFailure | null
  /** Forgets how the last one went. The signal is aborted when the user cancels. */
  start(id: HostId): AbortSignal
  fail(id: HostId, failure: CallFailure): void
  finish(id: HostId): void
  /** Gives up on the connection, which then ends without a failure. */
  cancel(id: HostId): void
  forgetFailure(id: HostId): void
  forgetFailures(): void
}

/**
 * How the connections to saved hosts are going, for the panel over the workspace and for
 * the cards of the start screen. `useHostSession` makes them.
 *
 * @example useHostAttemptStore().isConnecting(host.id)
 */
export const useHostAttemptStore = defineStore('hostAttempts', (): HostAttemptStore => {
  const running = reactive(new Map<HostId, AbortController>())
  const failures = reactive(new Map<HostId, CallFailure>())
  return {
    isConnecting: (id) => running.has(id),
    failureOf: (id) => failures.get(id) ?? null,
    start: (id) => {
      const controller = new AbortController()
      running.set(id, markRaw(controller))
      failures.delete(id)
      return controller.signal
    },
    fail: (id, failure) => failures.set(id, failure),
    finish: (id) => running.delete(id),
    cancel: (id) => running.get(id)?.abort(),
    forgetFailure: (id) => failures.delete(id),
    forgetFailures: () => failures.clear(),
  }
})
