import type { InjectionKey } from 'vue'
import type { LastConnection } from '../../types/hostcards/lastConnection'

/**
 * When the user last connected to each host, kept on the backend. `list` rejects with an
 * error that `readCallFailure` understands.
 */
export interface LastConnectionService {
  /** One for every host the user connected to. */
  list(): Promise<LastConnection[]>
  /** Calls the listener when the user connected to a host. Returns how to stop. */
  onChanged(listener: () => void): () => void
}

/**
 * Injects the service of the last connections.
 *
 * @example const service = injectRequired(lastConnectionServiceKey)
 */
export const lastConnectionServiceKey: InjectionKey<LastConnectionService> =
  Symbol('LastConnectionService')
