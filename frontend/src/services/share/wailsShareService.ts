import type { TabAccess } from '../../types/share/share'
import type { ShareService } from './shareService'

/** The functions Wails generates for ShareService in internal/app. */
export interface ShareBindings {
  TabAccess(id: string): PromiseLike<string>
  SetTabPrivate(id: string, isPrivate: boolean): PromiseLike<void>
  NoteShownTab(id: string): PromiseLike<void>
}

const accesses: readonly TabAccess[] = ['open', 'private', 'out_of_reach']

/** An unknown answer offers no switch, as it could say what is not so. */
function toAccess(sent: string): TabAccess {
  return accesses.find((known) => known === sent) ?? 'out_of_reach'
}

/**
 * Creates the ShareService that talks to the Go backend.
 *
 * @example createWailsShareService(shareBindings)
 */
export function createWailsShareService(bindings: ShareBindings): ShareService {
  return {
    tabAccess: async (id) => toAccess(await bindings.TabAccess(id)),
    setPrivate: async (id, isPrivate) => bindings.SetTabPrivate(id, isPrivate),
    noteShownTab: async (id) => bindings.NoteShownTab(id ?? ''),
  }
}
