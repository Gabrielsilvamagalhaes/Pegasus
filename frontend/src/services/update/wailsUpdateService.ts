import {
  changeKinds,
  type UpdateState,
  updatePhases,
  type VersionNews,
} from '../../types/update/update'
import type { CallFailure } from '../callFailure'
import type { UpdateService } from './updateService'

/** What a version brought, as the backend sends it. */
interface SentVersionNews {
  version: string
  published: string
  changes: { kind: string; title: string; text: string }[] | null
}

/** As the backend sends it: the generated types are wider than `UpdateState`. */
export type SentUpdateState = Omit<UpdateState, 'phase' | 'failure' | 'news'> & {
  news: SentVersionNews[] | null
  phase: string
  failure:
    | (Omit<CallFailure, 'params'> & { params?: Record<string, string | undefined> | null })
    | null
}

/** The functions Wails generates for UpdateService in internal/app. */
export interface UpdateBindings {
  UpdateState(): PromiseLike<SentUpdateState>
  CheckForUpdate(): PromiseLike<void>
  InstallUpdate(): PromiseLike<void>
  CancelUpdateDownload(): PromiseLike<void>
  SetAutomaticUpdateChecks(automatic: boolean): PromiseLike<void>
  RestartPegasus(agreedSessions: number): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface UpdateEventSource {
  On(name: 'update:changed', listener: () => void): () => void
}

function readFailure(sent: SentUpdateState['failure']): CallFailure | null {
  if (!sent) return null
  const params = Object.entries(sent.params ?? {}).map(([name, value]) => [name, value ?? ''])
  return { code: sent.code, detail: sent.detail, params: Object.fromEntries(params) }
}

function readNews(sent: SentUpdateState['news']): VersionNews[] {
  return (sent ?? []).map(({ changes, ...news }) => ({
    ...news,
    changes: (changes ?? []).map((change) => ({
      ...change,
      kind: changeKinds.find((known) => known === change.kind) ?? 'improved',
    })),
  }))
}

/**
 * Creates the UpdateService that talks to the Go backend.
 *
 * @example createWailsUpdateService(updateBindings, Events)
 */
export function createWailsUpdateService(
  bindings: UpdateBindings,
  events: UpdateEventSource,
): UpdateService {
  return {
    state: async () => {
      const sent = await bindings.UpdateState()
      const phase = updatePhases.find((known) => known === sent.phase) ?? 'idle'
      return { ...sent, phase, failure: readFailure(sent.failure), news: readNews(sent.news) }
    },
    onChanged: (listener) => events.On('update:changed', () => listener()),
    check: async () => bindings.CheckForUpdate(),
    install: async () => bindings.InstallUpdate(),
    cancelDownload: async () => bindings.CancelUpdateDownload(),
    setAutomatic: async (automatic) => bindings.SetAutomaticUpdateChecks(automatic),
    restart: async (agreedSessions) => bindings.RestartPegasus(agreedSessions),
  }
}
