import type { InjectionKey } from 'vue'
import type { HostIcon, ListedHostIcon } from '../../types/hosticons/hostIcon'
import type { HostId } from '../../types/hosts/host'

/**
 * The icons of the saved hosts, kept on the backend. Every call rejects with an error
 * that `readCallFailure` understands.
 */
export interface HostIconService {
  list(): Promise<ListedHostIcon[]>
  save(id: HostId, icon: HostIcon): Promise<void>
  /** Asks for a PNG or SVG file and returns a small PNG of it. Empty when none was chosen. */
  chooseImage(): Promise<string>
  /** Calls the listener when a server said what it runs. Returns how to stop. */
  onChanged(listener: () => void): () => void
}

/**
 * Injects the host icon service.
 *
 * @example const service = injectRequired(hostIconServiceKey)
 */
export const hostIconServiceKey: InjectionKey<HostIconService> = Symbol('HostIconService')
