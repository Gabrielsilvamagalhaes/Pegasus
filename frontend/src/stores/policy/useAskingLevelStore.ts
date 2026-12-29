import { defineStore } from 'pinia'
import type { HostId } from '../../types/hosts/host'
import type { PolicyLevel } from '../../types/policy/hostPolicy'

/** The levels at which the user is asked. */
export type AskingLevel = Exclude<PolicyLevel, 'automatic'>

/** The level each host had before auto mode. */
export interface AskingLevelStore {
  note(id: HostId, level: PolicyLevel): void
  /** The allowlist, which every host starts with, when nothing else was seen. */
  levelOf(id: HostId): AskingLevel
}

/**
 * Remembers at which level a host asked, until the window closes, so that leaving auto
 * mode does not loosen one where the user approves every command.
 *
 * @example useAskingLevelStore().note(host.id, 'approve_all')
 */
export const useAskingLevelStore = defineStore('askingLevel', (): AskingLevelStore => {
  const seen = new Map<HostId, AskingLevel>()
  return {
    note: (id, level) => {
      if (level !== 'automatic') seen.set(id, level)
    },
    levelOf: (id) => seen.get(id) ?? 'allowlist',
  }
})
