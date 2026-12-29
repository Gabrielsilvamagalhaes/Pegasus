import type {
  AgentChange,
  AgentChangeReach,
  ChangedSince,
  MissingVersion,
} from '../../types/agentchanges/agentChange'
import { readComparison, type SentComparison } from '../linediff/readComparison'
import type { AgentChangesService } from './agentChangesService'

/** As the backend sends it: the generated types are wider than `AgentChange`. */
export type SentAgentChange = Omit<AgentChange, 'tool' | 'approval' | 'missing' | 'reach'> &
  Record<'tool' | 'approval' | 'missing' | 'reach', string>

/** As the backend sends the answer of an undo or a redo. */
export interface SentOutcome {
  changed: (Omit<ChangedSince, 'effect'> & { effect: SentComparison }) | null
}

/** The functions Wails generates for AgentChangesService in internal/app. */
export interface AgentChangesBindings {
  ListAgentChanges(): PromiseLike<SentAgentChange[] | null>
  AgentChangeDifference(id: number): PromiseLike<SentComparison>
  UndoAgentChange(id: number, seen: string): PromiseLike<SentOutcome>
  RedoAgentChange(id: number, seen: string): PromiseLike<SentOutcome>
  DeleteAgentChanges(): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface AgentChangesEventSource {
  On(name: 'agentchanges:changed', listener: () => void): () => void
}

const reaches: readonly AgentChangeReach[] = ['connected', 'saved', 'gone']
const missingReasons: readonly MissingVersion[] = ['', 'too_large', 'unreadable', 'no_keyring']

function readChange(sent: SentAgentChange): AgentChange {
  return {
    ...sent,
    tool: sent.tool === 'edit' ? 'edit' : 'upload',
    approval: sent.approval === 'auto_mode' ? 'auto_mode' : 'user',
    missing: missingReasons.find((known) => known === sent.missing) ?? 'unreadable',
    reach: reaches.find((known) => known === sent.reach) ?? 'gone',
  }
}

/**
 * Creates the AgentChangesService that talks to the Go backend.
 *
 * @example createWailsAgentChangesService(agentChangesBindings, Events)
 */
export function createWailsAgentChangesService(
  bindings: AgentChangesBindings,
  events: AgentChangesEventSource,
): AgentChangesService {
  return {
    list: async () => ((await bindings.ListAgentChanges()) ?? []).map(readChange),
    difference: async (id) => readComparison(await bindings.AgentChangeDifference(id)),
    turn: async (direction, id, seen) => {
      const call = direction === 'undo' ? bindings.UndoAgentChange : bindings.RedoAgentChange
      const { changed } = await call.call(bindings, id, seen)
      return changed && { ...changed, effect: readComparison(changed.effect) }
    },
    deleteAll: async () => bindings.DeleteAgentChanges(),
    onChanged: (listener) => events.On('agentchanges:changed', () => listener()),
  }
}
