import { defineStore } from 'pinia'
import { shallowRef } from 'vue'
import type { ShareService } from '../../services/share/shareService'
import type { TabAccess } from '../../types/share/share'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What is known of which tabs agents can use. */
export interface TabAccessStore {
  /** `out_of_reach` until the backend told of the tab. */
  accessOf(id: TerminalSessionId): TabAccess
  read(service: ShareService, id: TerminalSessionId): Promise<void>
  /** Rejects when the tab stayed as it was. */
  setPrivate(service: ShareService, id: TerminalSessionId, isPrivate: boolean): Promise<void>
}

/**
 * Which tabs the agent can use, for the switch under a tab and the note over it.
 *
 * @example await useTabAccessStore().setPrivate(service, tab.sessionId, true)
 */
export const useTabAccessStore = defineStore('tabAccess', (): TabAccessStore => {
  const known = shallowRef<Partial<Record<TerminalSessionId, TabAccess>>>({})
  const asked: Partial<Record<TerminalSessionId, number>> = {}

  /** An answer counts only while nothing newer was asked or chosen for the tab. */
  function begin(id: TerminalSessionId): (access: TabAccess) => void {
    const turn = (asked[id] ?? 0) + 1
    asked[id] = turn
    return (access) => {
      if (asked[id] === turn) known.value = { ...known.value, [id]: access }
    }
  }

  return {
    accessOf: (id) => known.value[id] ?? 'out_of_reach',
    async read(service, id) {
      const note = begin(id)
      note(await service.tabAccess(id))
    },
    async setPrivate(service, id, isPrivate) {
      await service.setPrivate(id, isPrivate)
      begin(id)(isPrivate ? 'private' : 'open')
    },
  }
})
