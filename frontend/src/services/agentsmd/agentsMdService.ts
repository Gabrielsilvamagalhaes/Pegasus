import type { InjectionKey } from 'vue'
import type { AgentsMdFile } from '../../types/agentsmd/agentsMdFile'
import type { HostId } from '../../types/hosts/host'

/**
 * The AGENTS.md of each host, which are files on this computer. Every call rejects with an
 * error that `readCallFailure` understands.
 */
export interface AgentsMdService {
  read(id: HostId): Promise<AgentsMdFile>
  /**
   * Replaces the file, or removes it with a blank text. Rejects with `agentsmd.changed` when
   * the file is not the one of `seen` any more.
   */
  save(id: HostId, text: string, seen: string): Promise<AgentsMdFile>
  /** Shows the file in the file manager of the desktop. */
  show(id: HostId): Promise<void>
}

/**
 * Injects the service.
 *
 * @example const service = inject(agentsMdServiceKey, null)
 */
export const agentsMdServiceKey: InjectionKey<AgentsMdService> = Symbol('AgentsMdService')
