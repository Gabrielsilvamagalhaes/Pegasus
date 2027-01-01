import type { LastTab } from '../../../types/lasttabs/lastTab'

/** A kept tab on the host of the same name, overridable field by field. */
export function lastTab(name: string, over: Partial<LastTab> = {}): LastTab {
  const target = { address: `${name}.example`, port: 22, user: 'deploy' }
  const state = { directory: '', isPrivate: false }
  return {
    tabId: name,
    sessionId: `old-${name}`,
    hostId: name,
    label: name,
    ...target,
    ...state,
    ...over,
  }
}
