import type { AgentsMdFile } from '../../../types/agentsmd/agentsMdFile'
import type { HostId } from '../../../types/hosts/host'
import type { AgentsMdService } from '../agentsMdService'

/** What the backend rejects with. */
export function agentsMdError(code: string, detail = ''): Error {
  return new Error(code, { cause: { code: `agentsmd.${code}`, detail } })
}

/** Keeps the texts in memory, where the version is the text. Set `error` to make reading fail. */
export class FakeAgentsMdService implements AgentsMdService {
  error: Error | null = null
  saveError: Error | null = null
  readonly shown: HostId[] = []

  constructor(readonly texts: Record<HostId, string> = {}) {}

  async read(id: HostId): Promise<AgentsMdFile> {
    if (this.error) throw this.error
    const text = this.texts[id] ?? ''
    const path = `/home/me/.local/share/pegasus/servers/host-${id}/AGENTS.md`
    return { hostId: id, hostName: `host-${id}`, path, text, version: text }
  }

  async save(id: HostId, text: string, seen: string): Promise<AgentsMdFile> {
    if (this.saveError) throw this.saveError
    if (seen !== (this.texts[id] ?? '')) throw agentsMdError('changed')
    this.texts[id] = text
    return this.read(id)
  }

  async show(id: HostId): Promise<void> {
    this.shown.push(id)
  }
}
