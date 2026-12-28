import type { InjectionKey } from 'vue'
import type { UpdateState } from '../../types/update/update'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Updates of Pegasus. Every call rejects with an error `readCallFailure`
 * understands. `check` and `install` return at once: the state tells the rest.
 */
export interface UpdateService {
  state(): Promise<UpdateState>
  /** Tells that `state` may answer something else from now on. */
  onChanged(listener: () => void): Unsubscribe
  check(): Promise<void>
  install(): Promise<void>
  cancelDownload(): Promise<void>
  setAutomatic(automatic: boolean): Promise<void>
  /**
   * Closes the window and starts the installed version. It rejects with
   * `update.more_sessions` when that ends more sessions than the user agreed to.
   */
  restart(agreedSessions: number): Promise<void>
}

/**
 * Injects the update service.
 *
 * @example const service = inject(updateServiceKey, null)
 */
export const updateServiceKey: InjectionKey<UpdateService> = Symbol('UpdateService')
