import type { InjectionKey } from 'vue'
import type { HostId } from '../../types/hosts/host'

/**
 * The "allow agent" switch of each host, kept on the backend. Every call
 * rejects with an error that `readCallFailure` understands.
 */
export interface AgentAccessService {
  isAllowed(id: HostId): Promise<boolean>
  setAllowed(id: HostId, allowed: boolean): Promise<void>
}

/**
 * Injects the agent access service.
 *
 * @example const service = inject(agentAccessServiceKey, null)
 */
export const agentAccessServiceKey: InjectionKey<AgentAccessService> = Symbol('AgentAccessService')
