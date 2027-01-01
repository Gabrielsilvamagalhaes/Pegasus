import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { AgentsMdHost } from '../../types/agentsmd/agentsMdFile'
import type { HostId } from '../../types/hosts/host'

/** Whose AGENTS.md is open in the editor. */
export interface AgentsMdStore {
  opened: ShallowRef<AgentsMdHost | null>
  /** The host whose file was saved when the editor closed, until another one opens. */
  savedId: Ref<HostId | null>
  /** Whether the editor has text that no file has. The editor keeps it up to date. */
  hasUnsaved: Ref<boolean>
  /** Does nothing while there is unsaved text of another host: only the user gives that up. */
  open(host: AgentsMdHost): void
  close(): void
  /** Closes the editor after the file was saved. */
  closeSaved(): void
}

/**
 * The AGENTS.md in the editor, for whatever opens it: the settings of the host or the chat.
 *
 * @example useAgentsMdStore().open({ id: host.id, name: host.name })
 */
export const useAgentsMdStore = defineStore('agentsMd', (): AgentsMdStore => {
  const opened = shallowRef<AgentsMdHost | null>(null)
  const savedId = ref<HostId | null>(null)
  const hasUnsaved = ref(false)
  const close = () => {
    hasUnsaved.value = false
    opened.value = null
  }
  return {
    opened,
    savedId,
    hasUnsaved,
    open: (host) => {
      if (hasUnsaved.value && opened.value?.id !== host.id) return
      savedId.value = null
      opened.value = host
    },
    close,
    closeSaved: () => {
      savedId.value = opened.value?.id ?? null
      close()
    },
  }
})
